package upload_service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"
	"scale_models_hub/internal/repos/model_image_repo"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *UploadService) Upload(
	ctx context.Context,
	modelID,
	actorID int64,
	isAdmin bool,
	files []UploadFile,
) ([]models.ModelImage, error) {
	ownerID, err := s.models.GetOwnerID(ctx, modelID)
	if err != nil {
		return nil, err
	}
	if !isAdmin && ownerID != actorID {
		return nil, apperr.Forbidden("нет прав на загрузку фото к этой модели")
	}

	if len(files) == 0 {
		return nil, apperr.Validation("файлы не переданы", map[string]any{"files": "required"})
	}

	existing, err := s.images.CountByModelID(ctx, modelID)
	if err != nil {
		return nil, err
	}
	if int(existing)+len(files) > s.cfg.MaxImagesPerModel {
		return nil, apperr.Conflict(fmt.Sprintf(
			"не более %d фото на модель (уже %d, добавлено %d)",
			s.cfg.MaxImagesPerModel, existing, len(files)))
	}

	type prepared struct {
		data []byte
	}
	var preps []prepared
	for i, f := range files {
		if f.Size > s.cfg.MaxUploadSizeBytes {
			return nil, apperr.PayloadTooLarge(fmt.Sprintf(
				"файл #%d больше %d МБ", i+1, s.cfg.MaxUploadSizeBytes/(1024*1024)))
		}
		data, err := io.ReadAll(f.Reader)
		if err != nil {
			return nil, fmt.Errorf("read file #%d: %w", i+1, err)
		}
		if int64(len(data)) > s.cfg.MaxUploadSizeBytes {
			return nil, apperr.PayloadTooLarge(fmt.Sprintf(
				"файл #%d больше %d МБ", i+1, s.cfg.MaxUploadSizeBytes/(1024*1024)))
		}

		mime := http.DetectContentType(data)
		if !isAllowedMIME(mime) {
			return nil, apperr.Validation(fmt.Sprintf(
				"файл #%d: неподдерживаемый формат (%s)", i+1, mime),
				map[string]any{"file": i + 1, "mime": mime})
		}

		processed, err := processImage(data)
		if err != nil {
			return nil, apperr.Validation(fmt.Sprintf(
				"файл #%d: не удалось обработать изображение", i+1),
				map[string]any{"file": i + 1, "reason": err.Error()})
		}
		preps = append(preps, prepared{data: processed})
	}

	var (
		created []models.ModelImage
		written []string
	)
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		imgRepo := model_image_repo.NewModelImageRepository(tx)

		nextOrder, err := imgRepo.NextSortOrder(ctx, modelID)
		if err != nil {
			return err
		}

		for i, p := range preps {
			name := uuid.NewString() + ".jpg"
			relPath := "/uploads/models/" + name
			absPath := filepath.Join(s.cfg.UploadDir, "models", name)

			if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
				return fmt.Errorf("mkdir uploads: %w", err)
			}
			if err := os.WriteFile(absPath, p.data, 0o644); err != nil {
				return fmt.Errorf("write file: %w", err)
			}
			written = append(written, absPath)

			img, err := imgRepo.Create(ctx, modelID, relPath, nextOrder+i)
			if err != nil {
				return err
			}
			created = append(created, img)
		}
		return nil
	})
	if err != nil {
		for _, p := range written {
			_ = os.Remove(p)
		}
		return nil, err
	}
	return created, nil
}

func (s *UploadService) DeleteImage(ctx context.Context, modelID, imageID, actorID int64, isAdmin bool) error {
	ownerID, err := s.models.GetOwnerID(ctx, modelID)
	if err != nil {
		return err
	}
	if !isAdmin && ownerID != actorID {
		return apperr.Forbidden("нет прав на удаление фото")
	}

	img, err := s.images.GetByID(ctx, imageID)
	if err != nil {
		return err
	}
	if img.ModelID != modelID {
		return apperr.NotFound("фото не найдено у этой модели")
	}

	var relPath string
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		imgRepo := model_image_repo.NewModelImageRepository(tx)
		p, err := imgRepo.Delete(ctx, imageID)
		if err != nil {
			return err
		}
		relPath = p
		return nil
	})
	if err != nil {
		return err
	}

	// файл удаляем после коммита
	if relPath != "" {
		abs := s.absPath(relPath)
		if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
			// не фатально: запись удалена, файл мог быть уже удалён
			// логируем на уровне хендлера/сервиса
		}
	}
	return nil
}

// RemoveFiles удаляет файлы по относительным путям /uploads/... (после удаления модели).
func (s *UploadService) RemoveFiles(paths []string) {
	for _, p := range paths {
		if p == "" {
			continue
		}
		_ = os.Remove(s.absPath(p))
	}
}

func (s *UploadService) absPath(rel string) string {
	trimmed := rel
	const prefix = "/uploads/"
	if len(trimmed) >= len(prefix) && trimmed[:len(prefix)] == prefix {
		trimmed = trimmed[len(prefix):]
	}
	return filepath.Join(s.cfg.UploadDir, filepath.FromSlash(trimmed))
}

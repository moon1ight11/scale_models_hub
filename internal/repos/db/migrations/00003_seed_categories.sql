-- +goose Up
-- +goose StatementBegin
INSERT INTO
    categories (name, slug)
VALUES
    ('Автомобили', 'avtomobili'),
    ('Мотоциклы', 'motocikly'),
    ('Танки', 'tanki'),
    ('Самолёты', 'samolety'),
    ('Корабли', 'korabli'),
    ('Грузовики', 'gruzoviki'),
    ('Спецтехника', 'spectehnika');

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM categories
WHERE
    slug IN ('avtomobili', 'motocikly', 'tanki', 'samolety', 'korabli', 'gruzoviki', 'spectehnika');

-- +goose StatementEnd
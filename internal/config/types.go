package config

type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	MigrationsDir string

	JWTSecret     string
	AdminUsername string
	AdminPassword string

	Env            string
	LogLevel       string
	LogFile        string
	FrontendOrigin string
	BackendPort    string

	UploadDir         string
	MaxUploadSizeMB   int64
	MaxImagesPerModel int

	ReadTimeoutSec  int
	WriteTimeoutSec int
	RequestTimeout  int
}

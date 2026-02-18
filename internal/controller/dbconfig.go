package controller

import (
	"fmt"
)

type DBMetadata struct {
	NameofDB         string
	DB_VOLUME_NAME   string
	DB_VOLUME_TARGET string
	DB_IMAGE         string
	VAR_USERNAME     string
	VAR_PASSWORD     string
	VAR_DB           string
}

func GetMetadata(dbType string, version string) (DBMetadata, error) {
	configs := map[string]DBMetadata{
		"postgresql": {
			NameofDB:         "postgres",
			DB_VOLUME_TARGET: "/var/lib/postgresql",
			DB_VOLUME_NAME:   "postgres-data",
			DB_IMAGE:         "docker.io/library/postgres",
			VAR_USERNAME:     "POSTGRES_USER",
			VAR_PASSWORD:     "POSTGRES_PASSWORD",
			VAR_DB:           "POSTGRES_DB",
		},
		"mongodb": {
			NameofDB:         "mongodb",
			DB_IMAGE:         "docker.io/library/mongo",
			DB_VOLUME_NAME:   "mongo-data",
			DB_VOLUME_TARGET: "/data/db",
			VAR_USERNAME:     "MONGO_INITDB_ROOT_USERNAME",
			VAR_PASSWORD:     "MONGO_INITDB_ROOT_PASSWORD",
			VAR_DB:           "MONGO_INITDB_DATABASE",
		},
		"redis": {
			NameofDB:         "redis",
			DB_VOLUME_NAME:   "redis-data",
			DB_IMAGE:         "docker.io/library/redis",
			DB_VOLUME_TARGET: "/var/lib/redis/data",
			VAR_USERNAME:     "REDIS_USERNAME",
			VAR_PASSWORD:     "REDIS_PASSWORD",
			VAR_DB:           "REDIS_DB",
		},
	}

	meta, exists := configs[dbType]
	if !exists {
		return DBMetadata{}, fmt.Errorf("Unsupported Error in config DB %s", dbType)
	}
	if version == "" {
		version = "latest"
	}
	meta.DB_IMAGE = fmt.Sprintf("%s:%s", meta.DB_IMAGE, version)
	return meta, nil
}

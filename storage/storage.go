package storage

import (
	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/constants"
	"github.com/IzomSoftware/GinWrapper/storage/redis"
	"github.com/IzomSoftware/GinWrapper/storage/sql"
)

type Storage struct {
	SQL   *sql.Storage
	Redis *redis.Storage
}

func New(config *configuration.Config, creationSchema string) (*Storage, error) {
	storage := &Storage{}
	sql, err := initSQL(config, creationSchema)
	if err != nil {
		return nil, err
	}
	storage.SQL = sql

	redis, err := initRedis(config)
	if err != nil {
		return nil, err
	}
	storage.Redis = redis

	return storage, nil
}

func initSQL(config *configuration.Config, creationSchema string) (*sql.Storage, error) {
	databaseConfiguration := config.DatabaseConfiguration

	var storage *sql.Storage
	var err error

	if databaseConfiguration.MySQLConfiguration.Enabled {
		storage, err = sql.New(
			&configuration.SQLConfiguration{MySQLConfiguration: databaseConfiguration.MySQLConfiguration},
			&sql.MYSQLStorage{},
			creationSchema,
		)
	} else if databaseConfiguration.SQLiteConfiguration.Enabled {
		storage, err = sql.New(
			&configuration.SQLConfiguration{SQLiteConfiguration: databaseConfiguration.SQLiteConfiguration},
			&sql.SQLiteStorage{},
			creationSchema,
		)
	} else if databaseConfiguration.PostgreSQLConfiguration.Enabled {
		storage, err = sql.New(
			&configuration.SQLConfiguration{PostgreSQLConfiguration: databaseConfiguration.PostgreSQLConfiguration},
			&sql.PostgreSQLStorage{},
			creationSchema,
		)
	} else {
		return nil, constants.ErrNoStorageEnabled
	}

	if err != nil {
		return nil, err
	}

	if err := storage.SetupTables(); err != nil {
		return nil, err
	}
	if err := storage.Ping(); err != nil {
		return nil, err
	}

	return storage, nil
}

func initRedis(config *configuration.Config) (*redis.Storage, error) {
	databaseConfiguration := config.DatabaseConfiguration

	if databaseConfiguration.DedicatedRedisConfiguration.Enabled {
		return redis.New(
			&configuration.RedisConfiguration{DedicatedRedisConfiguration: databaseConfiguration.DedicatedRedisConfiguration},
			&redis.DedicatedRedisStorage{},
		)
	}

	if databaseConfiguration.EmbeddedRedisConfiguration.Enabled {
		return redis.New(
			&configuration.RedisConfiguration{EmbeddedRedisConfiguration: databaseConfiguration.EmbeddedRedisConfiguration},
			&redis.EmbeddedRedisStorage{},
		)
	}

	return nil, constants.ErrNoStorageEnabled
}

func (storage *Storage) Close() error {
	if storage.SQL != nil {
		if err := storage.SQL.Close(); err != nil {
			return err
		}
	}
	if storage.Redis != nil {
		storage.Redis.Close()
	}
	return nil
}

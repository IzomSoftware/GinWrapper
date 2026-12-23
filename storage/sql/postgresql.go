package sql

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/constants"
)

type PostgreSQLStorage struct{}

func (P *PostgreSQLStorage) GetDBPool(config *configuration.SQLConfiguration) (*sql.DB, error) {
	postgreSQLConfig := config.PostgreSQLConfiguration
	dataSourceName := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s default_query_exec_mode=simple_protocol",
		postgreSQLConfig.Hostname,
		postgreSQLConfig.Port,
		postgreSQLConfig.Username,
		postgreSQLConfig.Password,
		postgreSQLConfig.Database,
		postgreSQLConfig.SSLMode,
	)

	dbPool, err := sql.Open(constants.PostgreSQLDriverName, dataSourceName)
	if err != nil {
		return nil, err
	}

	dbPool.SetMaxOpenConns(postgreSQLConfig.MaxOpenConnections)
	dbPool.SetMaxIdleConns(postgreSQLConfig.MaxIdleConnections)
	dbPool.SetConnMaxLifetime(time.Duration(postgreSQLConfig.ConnectionsMaxLifetime) * time.Second)

	return dbPool, nil
}

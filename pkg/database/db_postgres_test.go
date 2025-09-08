package database

import (
	"background-job-service/internal/infrastructure/config"
	"testing"

	"github.com/stretchr/testify/suite"
	// "time"
)

type PostgresTestSuite struct {
	suite.Suite
}

func TestPostgres(t *testing.T) {
	suite.Run(t, new(PostgresTestSuite))
}

func (s *PostgresTestSuite) TestNewPostgresConnection() {
	// Test successful connection
	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "background_jobs",
		SSLMode:  "disable",
	}

	db, err := NewPostgresConnection(cfg)
	s.Require().NoError(err)
	s.Require().NotNil(db)
	defer db.Close()

	// Test connection settings
	// s.Equal(25, db.Stats().MaxOpenConnections)
	// s.Equal(10, db.Stats().MaxIdleConns)
	// s.Equal(300*time.Second, db.ConnMaxLifetime())

	// Test connection is alive
	err = db.Ping()
	s.NoError(err)
}

func (s *PostgresTestSuite) TestNewPostgresConnection_Failed() {
	// Test with invalid credentials
	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "invalid_user",
		Password: "invalid_password",
		DBName:   "invalid_db",
		SSLMode:  "disable",
	}

	db, err := NewPostgresConnection(cfg)
	s.Error(err)
	s.Nil(db)
	s.Contains(err.Error(), "failed to ping database")
}

func (s *PostgresTestSuite) TestNewPostgresConnection_InvalidHost() {
	// Test with invalid host
	cfg := config.DatabaseConfig{
		Host:     "invalid_host",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "background_jobs",
		SSLMode:  "disable",
	}

	db, err := NewPostgresConnection(cfg)
	s.Error(err)
	s.Nil(db)
	s.Contains(err.Error(), "failed to ping database")
}

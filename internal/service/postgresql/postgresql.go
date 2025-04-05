package postgresql

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

type Config struct {
	Uri         string
	Database    string
	Params      string
	MaxLifeTime int
	MaxOpenConn int
	MaxIdleConn int
}

func Init(config Config) (*gorm.DB, error) {
	client, err := ConnectToPostgreSQL(config)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func ConnectToPostgreSQL(config Config) (*gorm.DB, error) {
	connectUri := fmt.Sprintf("%s dbname=%s", config.Uri, config.Database)
	if config.Params != "" {
		connectUri = fmt.Sprintf("%s %s", connectUri, config.Params)
	}

	postgresqlClient, err := sql.Open("pgx", connectUri)
	if err != nil {
		logrus.Panic(err)
	}

	if config.MaxLifeTime == 0 {
		// https://github.com/go-sql-driver/mysql/issues/701#issuecomment-355713047
		postgresqlClient.SetConnMaxLifetime(10 * time.Second)
	} else {
		postgresqlClient.SetConnMaxLifetime(time.Duration(config.MaxLifeTime) * time.Second)
	}

	if config.MaxIdleConn != 0 {
		// `db.SetMaxIdleConns()` is recommended to be set same to (or greater than) `db.SetMaxOpenConns()`.
		// When it is smaller than `SetMaxOpenConns()`, connections can be opened and closed very frequently than you expect.
		// https://github.com/go-sql-driver/mysql#important-settings
		postgresqlClient.SetMaxIdleConns(config.MaxIdleConn)
	}

	if config.MaxOpenConn == 0 {
		// use 2 * cpu thread for connection pool is enough
		// NumCPU will get all available CPUs on host,
		// use GOMAXPROCS to get available CPU resource
		postgresqlClient.SetMaxOpenConns(runtime.GOMAXPROCS(0) * 2)
	} else {
		postgresqlClient.SetMaxOpenConns(config.MaxOpenConn)
	}

	//TODO: add debug mode
	newLogger := gormLogger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		gormLogger.Config{
			SlowThreshold:             200 * time.Millisecond, // Slow SQL threshold
			LogLevel:                  gormLogger.Warn,        // Log level
			IgnoreRecordNotFoundError: true,                   // Ignore ErrRecordNotFound error for logger
			ParameterizedQueries:      false,                  // Don't include params in the SQL log
			Colorful:                  true,                   // Enable color
		})

	ormOpt := &gorm.Config{
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		Logger: newLogger,
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: postgresqlClient,
	}), ormOpt)
	if err != nil {
		logrus.Panic(err)
	}
	// TODO: set db timezone
	return db, nil
}

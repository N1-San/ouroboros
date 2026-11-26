package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"

	"github.com/N1-San/ouroboros/internal/config"
	"github.com/go-sql-driver/mysql"
)

type Node struct {
	DB  *sql.DB
	Err error
}

type Manager struct {
	NodeA Node
	NodeB Node
}

func NewManager(ctx context.Context, settings config.DatabaseSettings) *Manager {
	return &Manager{
		NodeA: connect(ctx, settings.NodeA, settings),
		NodeB: connect(ctx, settings.NodeB, settings),
	}
}

func connect(
	ctx context.Context,
	cfg config.DatabaseConfig,
	settings config.DatabaseSettings,
) Node {
	driverConfig := mysql.NewConfig()
	driverConfig.User = cfg.User
	driverConfig.Passwd = cfg.Password
	driverConfig.Net = "tcp"
	driverConfig.Addr = net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))
	driverConfig.DBName = cfg.Name
	driverConfig.Timeout = settings.ConnectTimeout

	db, err := sql.Open("mysql", driverConfig.FormatDSN())
	if err != nil {
		return Node{Err: err}
	}

	db.SetMaxOpenConns(settings.MaxOpenConns)
	db.SetMaxIdleConns(settings.MaxIdleConns)
	db.SetConnMaxLifetime(settings.ConnMaxLifetime)

	pingCtx, cancel := context.WithTimeout(ctx, settings.ConnectTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return Node{Err: err}
	}

	return Node{DB: db}
}

func (m *Manager) Close() {
	if m.NodeA.DB != nil {
		_ = m.NodeA.DB.Close()
	}

	if m.NodeB.DB != nil {
		_ = m.NodeB.DB.Close()
	}
}

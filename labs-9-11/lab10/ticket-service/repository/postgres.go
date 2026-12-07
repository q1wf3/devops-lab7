package repository

import (
	"context"
	"database/sql"
	"errors"

	"example.com/ticket-service/ticket"
	_ "github.com/lib/pq"
)

type postgresRepo struct {
	db *sql.DB
}

func OpenPostgres(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("postgres", "")
	if err != nil {
		return nil, err
	}
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS tickets (
		id UUID PRIMARY KEY,
		event_name TEXT NOT NULL,
		seat TEXT NOT NULL,
		price DOUBLE PRECISION NOT NULL,
		sold BOOLEAN NOT NULL DEFAULT FALSE
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func NewPostgresRepository(db *sql.DB) ticket.Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) CreateTicket(ctx context.Context, t ticket.Ticket) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO tickets (id, event_name, seat, price, sold) VALUES ($1, $2, $3, $4, $5)",
		t.ID, t.EventName, t.Seat, t.Price, t.Sold)
	return err
}

func (r *postgresRepo) GetTicketByID(ctx context.Context, id string) (ticket.Ticket, error) {
	t := ticket.Ticket{ID: id}
	err := r.db.QueryRowContext(ctx,
		"SELECT event_name, seat, price, sold FROM tickets WHERE id = $1", id).
		Scan(&t.EventName, &t.Seat, &t.Price, &t.Sold)
	if errors.Is(err, sql.ErrNoRows) {
		return ticket.Ticket{}, ticket.ErrTicketNotFound
	}
	return t, err
}

func (r *postgresRepo) SellTicket(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		"UPDATE tickets SET sold = TRUE WHERE id = $1 AND NOT sold", id)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil || updated == 1 {
		return err
	}
	if _, err := r.GetTicketByID(ctx, id); err != nil {
		return err
	}
	return ticket.ErrTicketAlreadySold
}

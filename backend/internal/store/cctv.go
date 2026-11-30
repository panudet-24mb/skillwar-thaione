package store

import (
	"context"
	"encoding/json"
	"fmt"

	"thaione/backend/internal/model"
)

const cctvColumns = `id, camera_id, location_name, lat, lng, observed_at, vehicle_count, person_count, congestion_level, events, source, received_at`

func scanObservation(row interface{ Scan(...any) error }) (model.CCTVObservation, error) {
	var o model.CCTVObservation
	var raw []byte
	err := row.Scan(&o.ID, &o.CameraID, &o.LocationName, &o.Lat, &o.Lng, &o.ObservedAt,
		&o.VehicleCount, &o.PersonCount, &o.CongestionLevel, &raw, &o.Source, &o.ReceivedAt)
	if err != nil {
		return o, err
	}
	if err := json.Unmarshal(raw, &o.Events); err != nil {
		return o, fmt.Errorf("decode cctv events: %w", err)
	}
	if o.Events == nil {
		o.Events = []model.CCTVEvent{}
	}
	return o, nil
}

// InsertObservation stores CCTV metadata (FR4.1).
func (s *Store) InsertObservation(ctx context.Context, o model.CCTVObservation) (model.CCTVObservation, error) {
	if o.Events == nil {
		o.Events = []model.CCTVEvent{}
	}
	if o.Source == "" {
		o.Source = model.SourceIngest
	}
	events, err := json.Marshal(o.Events)
	if err != nil {
		return o, fmt.Errorf("encode cctv events: %w", err)
	}
	row := s.pool.QueryRow(ctx, `
		INSERT INTO cctv_observations (camera_id, location_name, lat, lng, observed_at, vehicle_count, person_count, congestion_level, events, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+cctvColumns,
		o.CameraID, o.LocationName, o.Lat, o.Lng, o.ObservedAt, o.VehicleCount, o.PersonCount, o.CongestionLevel, events, o.Source)
	saved, err := scanObservation(row)
	if err != nil {
		return saved, fmt.Errorf("insert cctv observation: %w", err)
	}
	return saved, nil
}

// LatestObservations returns the newest observation of each camera (FR4.2).
func (s *Store) LatestObservations(ctx context.Context) ([]model.CCTVObservation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cctvColumns+` FROM (
			SELECT DISTINCT ON (camera_id) `+cctvColumns+`
			FROM cctv_observations ORDER BY camera_id, observed_at DESC, id DESC
		) latest ORDER BY observed_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("latest cctv: %w", err)
	}
	defer rows.Close()
	items := []model.CCTVObservation{}
	for rows.Next() {
		o, err := scanObservation(rows)
		if err != nil {
			return nil, fmt.Errorf("scan cctv: %w", err)
		}
		items = append(items, o)
	}
	return items, rows.Err()
}

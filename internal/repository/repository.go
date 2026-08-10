package repository

import (
	"database/sql"
	"fmt"

	"github.com/Fwaich/game-keys-manager/internal/models"
)

type GameRepository struct {
	db *sql.DB
}

func NewGameRepository(db *sql.DB) *GameRepository {
	return &GameRepository{db: db}
}

func (r *GameRepository) SaveGameKeys(
	keys *models.GameKeys,
	pricePerUnit float64,
) error {

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("Transaction start error: %w", err)
	}
	defer tx.Rollback()

	gameID, err := r.getOrCreateEntity(tx, keys.Title, "games")
	if err != nil {
		return fmt.Errorf("error saving the game by name: %w", err)
	}

	platformID, err := r.getOrCreateEntity(tx, keys.Platform, "platforms")
	if err != nil {
		return fmt.Errorf("error saving the platform: %w", err)
	}

	regionID, err := r.getOrCreateEntity(tx, keys.Region, "regions")
	if err != nil {
		return fmt.Errorf("error saving the region: %w", err)
	}

	fmt.Printf("DEBUG: gameID=%d, platformID=%d, regionID=%d\n", gameID, platformID, regionID)

	purchaseId, err := r.createPurchase(
		tx,
		gameID, platformID, regionID,
		len(keys.CDKeys),
		pricePerUnit,
	)
	if err != nil {
		return fmt.Errorf("error creating the purchase: %w", err)
	}

	err = r.insertKeys(
		tx,
		keys.CDKeys,
		gameID, platformID, regionID, purchaseId,
	)
	if err != nil {
		return fmt.Errorf("error inserting the keys: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error transaction fixation: %w", err)
	}

	return nil
}

// ==== Private ====
func (r *GameRepository) getOrCreateEntity( //DRY and safety for current needs
	tx *sql.Tx, entityName string, tableName string,
) (int64, error) {
	var id int64
	query := fmt.Sprintf("SELECT id FROM %s WHERE name = ?", tableName)
	err := tx.QueryRow(query, entityName).Scan(&id)
	if err == sql.ErrNoRows {
		insertQuery := fmt.Sprintf("INSERT INTO %s (name) VALUES (?)", tableName)
		result, err := tx.Exec(insertQuery, entityName)
		if err != nil {
			return 0, err
		}

		return result.LastInsertId()
	}

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *GameRepository) createPurchase(
	tx *sql.Tx,
	gameID, platformID, regionID int64,
	quantity int,
	pricePerUnit float64,
) (int64, error) {
	result, err := tx.Exec(`
		INSERT INTO purchases (
			game_id, platform_id, region_id, 
			quantity, price_per_unit
		) VALUES (?, ?, ?, ?, ?)
	`,
		gameID, platformID, regionID,
		quantity, pricePerUnit,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *GameRepository) insertKeys(
	tx *sql.Tx,
	keys []string,
	gameID, platformID, regionID, purchaseID int64,
) error {
	stmt, err := tx.Prepare(`
		INSERT INTO cdkeys (
			key_value, game_id, platform_id, region_id, purchase_id
		) VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, key := range keys {
		_, err := stmt.Exec(key, gameID, platformID, regionID, purchaseID)
		if err != nil {
			return fmt.Errorf("error inserting the key %s: %w", key, err)
		}
	}

	return nil
}

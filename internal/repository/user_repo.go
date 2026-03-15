package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"practice5/internal/domain"
)

type RepoError string

func (e RepoError) Error() string {
	return string(e)
}

const (
	ErrFriendshipExists      RepoError = "friendship already exists"
	ErrInvalidFriendship     RepoError = "user_id and friend_id must be different"
	ErrUserNotFoundOrDeleted RepoError = "user not found or already deleted"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetPaginatedUsers(filter domain.UserFilter, params domain.PaginationParams) (domain.PaginatedResponse, error) {
	page := params.Page
	if page <= 0 {
		page = 1
	}

	pageSize := params.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize
	orderBy := whitelistOrderBy(params.OrderBy)

	whereClause, args, nextArg := buildUserFilters(filter, true, 1)
	args = append(args, pageSize, offset)

	query := fmt.Sprintf(`
		SELECT id, name, email, gender, birth_date, deleted_at, COUNT(*) OVER() AS total_count
		FROM users
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, nextArg, nextArg+1)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return domain.PaginatedResponse{}, fmt.Errorf("query paginated users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0, pageSize)
	totalCount := 0

	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Gender,
			&user.BirthDate,
			&user.DeletedAt,
			&totalCount,
		); err != nil {
			return domain.PaginatedResponse{}, fmt.Errorf("scan paginated users: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return domain.PaginatedResponse{}, fmt.Errorf("iterate paginated users: %w", err)
	}

	return domain.PaginatedResponse{
		Data:       users,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (r *Repository) GetCursorPaginatedUsers(filter domain.UserFilter, params domain.CursorParams) (domain.CursorPaginatedResponse, error) {
	pageSize := params.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	whereClause, args, nextArg := buildUserFilters(filter, true, 1)

	if params.Cursor != nil {
		if whereClause == "" {
			whereClause = fmt.Sprintf("WHERE id > $%d", nextArg)
		} else {
			whereClause += fmt.Sprintf(" AND id > $%d", nextArg)
		}
		args = append(args, *params.Cursor)
		nextArg++
	}

	args = append(args, pageSize+1)

	query := fmt.Sprintf(`
		SELECT id, name, email, gender, birth_date, deleted_at
		FROM users
		%s
		ORDER BY id
		LIMIT $%d
	`, whereClause, nextArg)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return domain.CursorPaginatedResponse{}, fmt.Errorf("query cursor paginated users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0, pageSize+1)
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Gender,
			&user.BirthDate,
			&user.DeletedAt,
		); err != nil {
			return domain.CursorPaginatedResponse{}, fmt.Errorf("scan cursor paginated users: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return domain.CursorPaginatedResponse{}, fmt.Errorf("iterate cursor paginated users: %w", err)
	}

	var nextCursor *int
	if len(users) > pageSize {
		users = users[:pageSize]
		cursor := users[len(users)-1].ID
		nextCursor = &cursor
	}

	return domain.CursorPaginatedResponse{
		Data:       users,
		NextCursor: nextCursor,
	}, nil
}

func (r *Repository) GetCommonFriends(userID1, userID2 int) ([]domain.User, error) {
	const query = `
		SELECT u.id, u.name, u.email, u.gender, u.birth_date, u.deleted_at
		FROM user_friends f1
		JOIN user_friends f2 ON f1.friend_id = f2.friend_id
		JOIN users u ON u.id = f1.friend_id
		WHERE f1.user_id = $1 AND f2.user_id = $2
	`

	rows, err := r.db.Query(query, userID1, userID2)
	if err != nil {
		return nil, fmt.Errorf("query common friends: %w", err)
	}
	defer rows.Close()

	friends := make([]domain.User, 0)
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Gender,
			&user.BirthDate,
			&user.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan common friends: %w", err)
		}
		friends = append(friends, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate common friends: %w", err)
	}

	return friends, nil
}

func (r *Repository) AddFriendship(userID, friendID int) error {
	if userID == friendID {
		return ErrInvalidFriendship
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	const insertQuery = `
		INSERT INTO user_friends (user_id, friend_id)
		VALUES ($1, $2)
	`

	if _, err := tx.Exec(insertQuery, userID, friendID); err != nil {
		if isUniqueViolation(err) {
			return ErrFriendshipExists
		}
		return fmt.Errorf("insert friendship direct: %w", err)
	}

	if _, err := tx.Exec(insertQuery, friendID, userID); err != nil {
		if isUniqueViolation(err) {
			return ErrFriendshipExists
		}
		return fmt.Errorf("insert friendship reverse: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) SoftDeleteUser(userID int) error {
	const query = `
		UPDATE users
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check soft delete result: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFoundOrDeleted
	}

	return nil
}

func (r *Repository) GetFriendRecommendations(userID int) ([]domain.User, error) {
	const query = `
		SELECT u.id, u.name, u.email, u.gender, u.birth_date, u.deleted_at,
		       COUNT(*) AS mutual_count
		FROM user_friends f1
		JOIN user_friends f2 ON f1.friend_id = f2.user_id
		JOIN users u ON u.id = f2.friend_id
		WHERE f1.user_id = $1
		  AND f2.friend_id <> $1
		  AND u.deleted_at IS NULL
		  AND f2.friend_id NOT IN (
		      SELECT friend_id FROM user_friends WHERE user_id = $1
		  )
		GROUP BY u.id, u.name, u.email, u.gender, u.birth_date, u.deleted_at
		ORDER BY mutual_count DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("query friend recommendations: %w", err)
	}
	defer rows.Close()

	recommendations := make([]domain.User, 0)
	for rows.Next() {
		var user domain.User
		var mutualCount int
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Gender,
			&user.BirthDate,
			&user.DeletedAt,
			&mutualCount,
		); err != nil {
			return nil, fmt.Errorf("scan friend recommendations: %w", err)
		}
		recommendations = append(recommendations, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate friend recommendations: %w", err)
	}

	return recommendations, nil
}

func whitelistOrderBy(orderBy string) string {
	switch strings.ToLower(strings.TrimSpace(orderBy)) {
	case "id", "name", "email", "gender", "birth_date":
		return strings.ToLower(strings.TrimSpace(orderBy))
	default:
		return "id"
	}
}

func buildUserFilters(filter domain.UserFilter, includeStatus bool, startArg int) (string, []any, int) {
	conditions := make([]string, 0, 6)
	args := make([]any, 0, 6)
	argPos := startArg

	if filter.ID != nil {
		conditions = append(conditions, fmt.Sprintf("id = $%d", argPos))
		args = append(args, *filter.ID)
		argPos++
	}

	if filter.Name != nil {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argPos))
		args = append(args, "%"+*filter.Name+"%")
		argPos++
	}

	if filter.Email != nil {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", argPos))
		args = append(args, "%"+*filter.Email+"%")
		argPos++
	}

	if filter.Gender != nil {
		conditions = append(conditions, fmt.Sprintf("gender = $%d", argPos))
		args = append(args, *filter.Gender)
		argPos++
	}

	if filter.BirthDate != nil {
		conditions = append(conditions, fmt.Sprintf("birth_date = $%d", argPos))
		args = append(args, *filter.BirthDate)
		argPos++
	}

	if includeStatus && filter.Status != nil {
		switch strings.ToLower(strings.TrimSpace(*filter.Status)) {
		case "active":
			conditions = append(conditions, "deleted_at IS NULL")
		case "deleted":
			conditions = append(conditions, "deleted_at IS NOT NULL")
		}
	}

	if len(conditions) == 0 {
		return "", args, argPos
	}

	return "WHERE " + strings.Join(conditions, " AND "), args, argPos
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

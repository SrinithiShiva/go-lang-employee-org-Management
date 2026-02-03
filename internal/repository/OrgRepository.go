package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/EmployeeOrgManagement/internal/model"
	"github.com/huandu/go-sqlbuilder"
	"github.com/redis/go-redis/v9"
)

type OrgRepo struct {
	db  *sql.DB
	RDB *redis.Client
}

func GetOrgRepo(db *sql.DB, RDB *redis.Client) *OrgRepo {
	return &OrgRepo{
		db:  db,
		RDB: RDB,
	}
}
func (OrgRepo *OrgRepo) AddOrg(org model.Organization) error {
	sb := sqlbuilder.NewInsertBuilder()
	sb.InsertInto("Organization")
	sb.Cols("org_name")
	sb.Values(org.OrgName)

	query, args := sb.Build()
	_, err := OrgRepo.db.Exec(query, args...)
	return err
}
func (OrgRepo *OrgRepo) DeleteOrg(id int) error {
	sb := sqlbuilder.NewDeleteBuilder()
	sb.DeleteFrom("Organization")
	sb.Where(sb.Equal("org_id", id))
	query, args := sb.Build()
	_, err := OrgRepo.db.Exec(query, args...)
	return err
}

type Org struct {
	Id   int
	Name string
}

func (OrgRepo *OrgRepo) GetOrg(size int, offset int) ([]Org, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("org_id", "org_name").
		From("Organization").
		OrderBy("org_id").
		Limit(size).
		Offset(offset)
	query, args := sb.Build()

	rows, err := OrgRepo.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orgs []Org

	for rows.Next() {
		var o Org
		rows.Scan(&o.Id, &o.Name)
		orgs = append(orgs, o)
	}
	return orgs, nil
}
func (orgrepo *OrgRepo) GetOrgById(id int) (Org, error) {
	cacheKey := "org" + string(id)
	val, err := orgrepo.RDB.Get(context.Background(), cacheKey).Result()
	if err == nil {
		// cache hit
		var org Org
		fmt.Println("From Cache")
		json.Unmarshal([]byte(val), &org)
		return org, nil
	}
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("org_id", "org_name").
		From("Organization").
		Where(sb.Equal("org_id", id))
	query, args := sb.Build()

	var org Org
	err = orgrepo.db.QueryRow(query, args...).Scan(&org.Id, &org.Name)
	if err != nil {
		return Org{}, nil
	}
	bytes, _ := json.Marshal(org)
	orgrepo.RDB.Set(context.Background(), cacheKey, bytes, 2*time.Minute)
	return org, nil
}

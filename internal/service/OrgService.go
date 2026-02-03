package service

import (
	"errors"

	"github.com/EmployeeOrgManagement/internal/model"
	"github.com/EmployeeOrgManagement/internal/repository"
)

type OrgService struct {
	repo *repository.OrgRepo
}

func GetOrgService(repository *repository.OrgRepo) *OrgService {
	return &OrgService{repo: repository}
}
func (OrgService *OrgService) AddOrg(org model.Organization) error {
	if org.OrgName == "" {
		return errors.New("OrgName is Empty")
	}
	return OrgService.repo.AddOrg(org)
}
func (OrgService *OrgService) DeleteOrg(id int) error {
	return OrgService.repo.DeleteOrg(id)
}
func (OrgService *OrgService) GetOrg(size int, offset int) ([]repository.Org, error) {
	return OrgService.repo.GetOrg(size, offset)
}
func (OrgService *OrgService) GetOrgById(id int) (repository.Org, error) {
	return OrgService.repo.GetOrgById(id)
}

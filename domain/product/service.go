package product

import (
	"errors"
	"regexp"
)

var (
	ErrValidation      = errors.New("validation error")
	ErrInvalidImageURL = errors.New("Format URL gambar tidak valid. Harus https:// dan berakhiran .jpg/.jpeg/.png/.webp")
)

// imageURLPattern samain persis sama ProductWriteRequest.image_url di
// docs/satuklik-api.yml: wajib https:// dan berakhiran salah satu ekstensi ini.
var imageURLPattern = regexp.MustCompile(`^https://.*\.(jpg|jpeg|png|webp)$`)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type WriteInput struct {
	Name        string
	Price       float64
	Description string
	StockQty    int
	ImageURL    *string
}

func (s *Service) List() ([]Product, error) {
	return s.repo.List()
}

func (s *Service) Get(id int64) (*Product, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Create(in WriteInput) (*Product, error) {
	if err := validateWrite(in); err != nil {
		return nil, err
	}
	p := &Product{
		Name: in.Name, Price: in.Price, Description: in.Description,
		StockQty: in.StockQty, ImageURL: in.ImageURL,
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Update(id int64, in WriteInput) (*Product, error) {
	if err := validateWrite(in); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetByID(id); err != nil {
		return nil, err
	}
	p := &Product{
		ID: id, Name: in.Name, Price: in.Price, Description: in.Description,
		StockQty: in.StockQty, ImageURL: in.ImageURL,
	}
	if err := s.repo.Update(p); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *Service) Delete(id int64) error {
	return s.repo.Delete(id)
}

func validateWrite(in WriteInput) error {
	if in.Name == "" || in.Price < 0 || in.StockQty < 0 {
		return ErrValidation
	}
	if in.ImageURL != nil && *in.ImageURL != "" && !imageURLPattern.MatchString(*in.ImageURL) {
		return ErrInvalidImageURL
	}
	return nil
}

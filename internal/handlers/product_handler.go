package handlers

import (
	"fmt"
	"net/http"
	"repo_pattern/internal/models"
	"repo_pattern/internal/repository"
	"repo_pattern/internal/utils"
	"strconv"
)

type ProductHandler struct {
	Repo *repository.ProductRepository
}

func (p *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	data, err := p.Repo.GetAll()
	if err != nil {
		http.Error(w, "error", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		message := map[string]string{
			"message": "No Product Data",
		}
		utils.WriteJson(w, http.StatusNotFound, message)
		return
	}

	message := map[string]any{
		"statusCode": http.StatusOK,
		"data":       data,
	}
	utils.WriteJson(w, http.StatusOK, message)

}

func (p *ProductHandler) GetProductById(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		http.Error(w, "Wrong ID ", http.StatusBadRequest)
		return
	}
	utils.ReadJson(r, &id)
	data, err := p.Repo.GetProductById(id)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	if len(data) == 0 {
		message := map[string]string{
			"message": "Product not found",
		}
		utils.WriteJson(w, http.StatusNotFound, message)
		return
	}

	utils.WriteJson(w, http.StatusOK, data)

}
func (p *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var input models.Products
	utils.ReadJson(r, &input)
	err := p.Repo.CreateProduct(input.NAME, input.DESCRIPTION)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	message := map[string]string{
		"messages": fmt.Sprintf("Products %s Created Succesfully !", input.NAME),
	}
	utils.WriteJson(w, http.StatusCreated, message)
}

func (p *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		http.Error(w, "Wrong ID Format", http.StatusBadRequest)
	}

	var input models.Products
	utils.ReadJson(r, &input)
	err = p.Repo.UpdateProduct(id, input)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
	message := map[string]string{
		"messages": fmt.Sprintf("Products %s Updated Succesfully !", input.NAME),
	}
	utils.WriteJson(w, http.StatusOK, message)
}

func (p *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		http.Error(w, "Wrong ID Format", http.StatusBadRequest)
		return
	}
	utils.ReadJson(r, &id)
	is_deleted := p.Repo.DeleteProduct(id)
	if !is_deleted {
		http.Error(w, "ID Not Found", http.StatusNotFound)
		return
	}
	message := map[string]string{
		"message": "Product Deleted",
	}
	utils.WriteJson(w, http.StatusOK, message)
}

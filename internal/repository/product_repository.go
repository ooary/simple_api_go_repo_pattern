package repository

import (
	"database/sql"
	"repo_pattern/internal/models"
)

type ProductRepository struct {
	DB *sql.DB
}

func (r *ProductRepository) GetAll() ([]models.Products, error) {
	query := "SELECT id,name,description from products"
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Products

	for rows.Next() {
		var p models.Products
		if err := rows.Scan(&p.ID, &p.NAME, &p.DESCRIPTION); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) CreateProduct(name string, description string) error {
	query := "INSERT INTO products (name,description) VALUES(?,?)"

	_, err := r.DB.Exec(query, name, description)
	return err
}

func (r *ProductRepository) GetProductById(id int64) ([]models.Products, error) {
	query := "SELECT id,name,description from products where id = ?"
	rows, err := r.DB.Query(query, id)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Products

	for rows.Next() {
		var p models.Products
		if err := rows.Scan(&p.ID, &p.NAME, &p.DESCRIPTION); err != nil {
			return nil, err
		}
		products = append(products, p)

	}
	return products, nil
}

func (r *ProductRepository) UpdateProduct(id int64, p models.Products) error {
	query := "UPDATE products SET name = ?, description = ? where id =?"
	_, err := r.DB.Exec(query, p.NAME, p.DESCRIPTION, id)

	return err

}
func (r *ProductRepository) DeleteProduct(id int64) bool {
	query := "DELETE FROM products Where id = ?"
	res, err := r.DB.Exec(query, id)
	if err != nil {
		return false
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return false
	}

	return true
}

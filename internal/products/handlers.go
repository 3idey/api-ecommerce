package products

import (
	"log"
	"net/http"

	"strconv"

	repo "github.com/3idey/ecom/internal/adapters/psql/sqlc"
	"github.com/3idey/ecom/internal/auth"
	"github.com/3idey/ecom/internal/json"
	"github.com/go-chi/chi/v5"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}
func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, products, http.StatusOK)
}
func (h *handler) FindProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	product, err := h.service.FindProductByID(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, product, http.StatusOK)
}

func (h *handler) AddProduct(w http.ResponseWriter, r *http.Request) {

	_, ok := auth.GetUserID(r)
	if !ok {
		http.Error(w, "user id not found in context", http.StatusInternalServerError)
		return
	}
	if !auth.IsAdmin(r) {
		http.Error(w, "admin access required", http.StatusForbidden)
		return
	}

	var product repo.Product
	err := json.Read(r, &product)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, err = h.service.AddProduct(r.Context(), product.Name, product.PriceInCents)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, product, http.StatusOK)
}

func (h *handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	_, ok := auth.GetUserID(r)
	if !ok {
		http.Error(w, "user id not found in context", http.StatusInternalServerError)
		return
	}
	if !auth.IsAdmin(r) {
		http.Error(w, "admin access required", http.StatusForbidden)
		return
	}
	var product repo.Product
	err = json.Read(r, &product)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, err = h.service.UpdateProduct(r.Context(), id, product.Name, product.PriceInCents)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, product, http.StatusOK)
}
func (h *handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	_, ok := auth.GetUserID(r)
	if !ok {
		http.Error(w, "user id not found in context", http.StatusInternalServerError)
		return
	}
	if !auth.IsAdmin(r) {
		http.Error(w, "admin access required", http.StatusForbidden)
		return
	}
	product, err := h.service.DeleteProduct(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, product, http.StatusOK)
}

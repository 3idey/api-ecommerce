package orders

import (
	"log"
	"net/http"
	"strconv"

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
func (h *handler) ListOrders(w http.ResponseWriter, r *http.Request) {

	orders, err := h.service.ListOrders(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, orders, http.StatusOK)
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	_, ok := auth.GetUserID(r)
	if !ok {
		http.Error(w, "user id not found in context", http.StatusInternalServerError)
		return
	}

	var tempOrder createOrderParams
	if err := json.Read(r, &tempOrder); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.service.PlaceOrder(r.Context(), tempOrder)
	json.Write(w, createdOrder, http.StatusOK)
}
func (h *handler) FindOrderByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}

	order, err := h.service.FindOrderByID(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, order, http.StatusOK)
}
func (h *handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}

	_, ok := auth.GetUserID(r)
	if !ok {
		http.Error(w, "user id not found in context", http.StatusInternalServerError)
		return
	}

	order, err := h.service.DeleteOrder(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, order, http.StatusOK)
}

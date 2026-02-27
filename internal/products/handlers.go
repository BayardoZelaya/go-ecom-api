package products

import (
	"log"
	"net/http"
	"strconv"

	repo "github.com/BayardoZelaya/go-ecom-api/internal/adapters/postgresql/sqlc"
	"github.com/BayardoZelaya/go-ecom-api/internal/json"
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
	// 1. Call the service -> ListProduct

	products, err := h.service.ListProducts(r.Context())

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Return JSON in an HTTP Response
	json.Write(w, http.StatusOK, products)
}

func (h *handler) FindProductByID(w http.ResponseWriter, r *http.Request) {
	// 1. Call the service -> FindProductByID

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusNotFound)
		return
	}

	product, err := h.service.FindProductByID(r.Context(), id)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Return JSON in an HTTP Response
	json.Write(w, http.StatusOK, product)
}

func (h *handler) FindProductByName(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	product, err := h.service.FindProductByName(r.Context(), name)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)
}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var arg repo.CreateProductParams
	if err := json.Read(r, &arg); err != nil {
		log.Println(err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create Idempotency by checking if product with the same name already exists
	existingProduct, err := h.service.FindProductByName(r.Context(), arg.Name)
	if err == nil && existingProduct.ID != 0 {
		// Product with the same name already exists, return it
		json.Write(w, http.StatusOK, existingProduct)
		return
	}

	if err := h.service.CreateProduct(r.Context(), arg); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

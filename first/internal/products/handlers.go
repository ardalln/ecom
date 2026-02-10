package products

import (
	json "first/internal/json"
	"log"
	"net/http"
)

type handler struct {
	service Service
}

func NewHandler(Service Service) *handler {
	return &handler{
		service: Service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)
}

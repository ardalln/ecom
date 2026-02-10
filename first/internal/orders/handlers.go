package orders

import (
	"first/internal/json"
	"log"
	"net/http"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var tempOrder CreateOrderParams
	if err := json.Read(r, &tempOrder); err != nil {
		log.Println("error decoding request body: ", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if err != nil {
		log.Println("error decoding request body: ", err)
		http.Error(w, "bad request", http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusCreated, createdOrder)
}

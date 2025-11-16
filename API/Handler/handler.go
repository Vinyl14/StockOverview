package handler

import (
	"encoding/json"
	"net/http"
	service "stockoverview/API/Service"
	middleware "stockoverview/API/middleware"
)

type stockHandler struct {
	service service.StockService
}

func NewStockHandler(s service.StockService) *stockHandler {
	return &stockHandler{service: s}
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (h *stockHandler) AddUser(w http.ResponseWriter, r *http.Request) {
	// Implementation for adding user
	newUser, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdUserID, err := h.service.CreateUser(newUser)
	if err != nil {
		if err == service.ErrUserExists {
			respondWithError(w, http.StatusBadRequest, "User already exists")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to create user")
		}
		return
	}
	respondWithJSON(w, http.StatusCreated, map[string]string{"id": createdUserID.String()})
}

func (h *stockHandler) Login(w http.ResponseWriter, r *http.Request) {
	loginUser, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tokenString, err := h.service.LoginService(loginUser)

	if err != nil {
		if err == service.ErrUserNotFound || err == service.ErrInvalidPassword {
            respondWithError(w, http.StatusUnauthorized, "invalid email or password")
        } else {
			respondWithError(w, http.StatusInternalServerError, "failed to login")
		}
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

func (h *stockHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
    // Jika kode sampai di sini, AuthMiddleware sudah memvalidasi token.
    // Kita hanya perlu mengirim status 200 OK.

    claims, ok := middleware.GetUserClaimsFromContext(r.Context()) // Anda perlu membuat helper ini
    if !ok {
        respondWithError(w, http.StatusInternalServerError, "Could not get user claims")
        return
    }

    respondWithJSON(w, http.StatusOK, map[string]interface{}{
        "message": "Token is valid",
        "user": claims,
    })
}

func (h *stockHandler) AddStock(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "could not get user id")
		return
	}
	
	newStock, ok := middleware.GetStockFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdStock, err := h.service.CreateStock(newStock, userID)
	if err != nil {
		if err == service.ErrStockExists {
			respondWithError(w, http.StatusBadRequest, "Invalid Request body")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to insert stock")
		}
		return
	}
	respondWithJSON(w, http.StatusCreated, createdStock)
}

func (h *stockHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.GetStockIDFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid stock ID")
		return
	}

	updatedStock, ok := middleware.GetStockFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resultStock, err := h.service.UpdateStock(id, updatedStock)
	if err != nil {
		if err == service.ErrStockNotFound {
			respondWithError(w, http.StatusNotFound, "Stock not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to update stock")
		}
		return
	}
	respondWithJSON(w, http.StatusOK, resultStock)
}

func (h *stockHandler) ViewStock(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "could not get user id")
		return
	}
	
	stocks, err := h.service.GetAllStocks(userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve stocks")
		return
	}

	respondWithJSON(w, http.StatusOK, stocks)
}

func (h *stockHandler) DeleteStock(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.GetStockIDFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "could not get id")
		return
	}

	err := h.service.DeleteStock(id)
	if err != nil {
		if err == service.ErrStockNotFound {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, "fail to delete stock")
		}
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "stock deleted successfully"})

}

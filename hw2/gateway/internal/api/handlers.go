package api

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "time"
)

type Handler struct {
    ledgerServiceURL string
    client           *http.Client
}

func NewHandler(ledgerURL string) *Handler {
    if ledgerURL == "" {
        ledgerURL = "http://localhost:8080"
    }
    return &Handler{
        ledgerServiceURL: ledgerURL,
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

// GetSummaryReport handles report generation with timeout support
func (h *Handler) GetSummaryReport(w http.ResponseWriter, r *http.Request) {
    from := r.URL.Query().Get("from")
    to := r.URL.Query().Get("to")

    // Validate parameters
    if from == "" || to == "" {
        h.sendError(w, "Parameters 'from' and 'to' are required", http.StatusBadRequest)
        return
    }

    // Validate date format (basic validation)
    if !isValidDate(from) || !isValidDate(to) {
        h.sendError(w, "Invalid date format. Use YYYY-MM-DD", http.StatusBadRequest)
        return
    }

    log.Printf("📊 Generating report from %s to %s", from, to)

    // Create request to ledger service
    ledgerURL := fmt.Sprintf("%s/reports/summary?from=%s&to=%s", 
        h.ledgerServiceURL, from, to)
    
    req, err := http.NewRequestWithContext(r.Context(), "GET", ledgerURL, nil)
    if err != nil {
        h.sendError(w, "Failed to create request", http.StatusInternalServerError)
        return
    }

    // Execute request
    resp, err := h.client.Do(req)
    if err != nil {
        // Check if error is due to context cancellation/timeout
        if r.Context().Err() == context.DeadlineExceeded {
            log.Println("⏰ Request timeout from gateway")
            h.sendError(w, "Request timeout", http.StatusGatewayTimeout)
        } else {
            log.Printf("❌ Failed to get report: %v", err)
            h.sendError(w, "Failed to get report: "+err.Error(), http.StatusInternalServerError)
        }
        return
    }
    defer resp.Body.Close()

    // Handle ledger service response
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        log.Printf("⚠️ Ledger service error: %d - %s", resp.StatusCode, string(body))
        h.sendError(w, fmt.Sprintf("Ledger service error: %s", string(body)), resp.StatusCode)
        return
    }

    // Forward successful response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    
    // Copy response body
    _, err = io.Copy(w, resp.Body)
    if err != nil {
        h.sendError(w, "Failed to write response", http.StatusInternalServerError)
    }
}

// Helper function to send error responses
func (h *Handler) sendError(w http.ResponseWriter, message string, statusCode int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(map[string]string{
        "error": message,
    })
}

// Basic date validation
func isValidDate(date string) bool {
    if len(date) != 10 {
        return false
    }
    // Simple format check
    _, err := time.Parse("2006-01-02", date)
    return err == nil
}

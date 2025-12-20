package api

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "strconv"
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

    if from == "" || to == "" {
        h.sendError(w, "Parameters 'from' and 'to' are required", http.StatusBadRequest)
        return
    }

    if !isValidDate(from) || !isValidDate(to) {
        h.sendError(w, "Invalid date format. Use YYYY-MM-DD", http.StatusBadRequest)
        return
    }

    log.Printf("📊 Generating report from %s to %s", from, to)

    ledgerURL := fmt.Sprintf("%s/reports/summary?from=%s&to=%s", 
        h.ledgerServiceURL, from, to)
    
    req, err := http.NewRequestWithContext(r.Context(), "GET", ledgerURL, nil)
    if err != nil {
        h.sendError(w, "Failed to create request", http.StatusInternalServerError)
        return
    }

    resp, err := h.client.Do(req)
    if err != nil {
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

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        log.Printf("⚠️ Ledger service error: %d - %s", resp.StatusCode, string(body))
        h.sendError(w, fmt.Sprintf("Ledger service error: %s", string(body)), resp.StatusCode)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    
    _, err = io.Copy(w, resp.Body)
    if err != nil {
        h.sendError(w, "Failed to write response", http.StatusInternalServerError)
    }
}

// BulkImport handles bulk import of transactions
func (h *Handler) BulkImport(w http.ResponseWriter, r *http.Request) {
    // Parse workers parameter
    workersStr := r.URL.Query().Get("workers")
    workers := 3 // Default value
    if workersStr != "" {
        if w, err := strconv.Atoi(workersStr); err == nil && w > 0 {
            workers = w
        }
    }

    // Read request body
    body, err := io.ReadAll(r.Body)
    if err != nil {
        h.sendError(w, "Failed to read request body", http.StatusBadRequest)
        return
    }
    defer r.Body.Close()

    // Validate JSON is an array
    if len(body) == 0 {
        h.sendError(w, "Empty request body", http.StatusBadRequest)
        return
    }

    // Basic JSON validation
    if !json.Valid(body) {
        h.sendError(w, "Invalid JSON format", http.StatusBadRequest)
        return
    }

    log.Printf("📦 Bulk import request: %d bytes, %d workers", len(body), workers)

    // Forward request to ledger service
    ledgerURL := fmt.Sprintf("%s/transactions/bulk?workers=%d", h.ledgerServiceURL, workers)
    
    req, err := http.NewRequestWithContext(r.Context(), "POST", ledgerURL, bytes.NewReader(body))
    if err != nil {
        h.sendError(w, "Failed to create request", http.StatusInternalServerError)
        return
    }
    
    req.Header.Set("Content-Type", "application/json")

    resp, err := h.client.Do(req)
    if err != nil {
        if r.Context().Err() == context.DeadlineExceeded {
            log.Println("⏰ Bulk import timeout")
            h.sendError(w, "Request timeout", http.StatusGatewayTimeout)
        } else {
            log.Printf("❌ Failed to process bulk import: %v", err)
            h.sendError(w, "Failed to process bulk import: "+err.Error(), http.StatusInternalServerError)
        }
        return
    }
    defer resp.Body.Close()

    // Read response from ledger
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        h.sendError(w, "Failed to read ledger response", http.StatusInternalServerError)
        return
    }

    // Forward the response with the same status code
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(resp.StatusCode)
    
    if _, err := w.Write(respBody); err != nil {
        log.Printf("Failed to write response: %v", err)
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
    _, err := time.Parse("2006-01-02", date)
    return err == nil
}

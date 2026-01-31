package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/isIbra/snip/internal/clipboard"
)

const (
	maxDisplayLength = 100
	defaultHistorySize = 20
)

// ClipItem represents a single clipboard entry
type ClipItem struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// History manages the clipboard history
type History struct {
	Items []ClipItem `json:"items"`
	path  string
}

// NewHistory creates a new history instance
func NewHistory() (*History, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	snipDir := filepath.Join(homeDir, ".snip")
	if err := os.MkdirAll(snipDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create .snip directory: %w", err)
	}

	historyPath := filepath.Join(snipDir, "history.json")
	history := &History{path: historyPath}

	if err := history.load(); err != nil {
		// If file doesn't exist, start with empty history
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load history: %w", err)
		}
	}

	return history, nil
}

// load reads the history from disk
func (h *History) load() error {
	data, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, h)
}

// save writes the history to disk
func (h *History) save() error {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal history: %w", err)
	}

	return os.WriteFile(h.path, data, 0644)
}

// addItem adds a new item to the history
func (h *History) addItem(content string) error {
	// Don't add empty content
	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}

	// Check if this content is already the most recent
	if len(h.Items) > 0 && h.Items[0].Content == content {
		return nil
	}

	// Remove any existing items with the same content
	var filtered []ClipItem
	for _, item := range h.Items {
		if item.Content != content {
			filtered = append(filtered, item)
		}
	}

	// Create new item with incremental ID
	maxID := 0
	for _, item := range filtered {
		if item.ID > maxID {
			maxID = item.ID
		}
	}

	newItem := ClipItem{
		ID:        maxID + 1,
		Content:   content,
		Timestamp: time.Now(),
	}

	// Prepend the new item
	h.Items = append([]ClipItem{newItem}, filtered...)

	// Keep only the most recent 1000 items
	if len(h.Items) > 1000 {
		h.Items = h.Items[:1000]
	}

	return h.save()
}

// getItem retrieves an item by ID
func (h *History) getItem(id int) *ClipItem {
	for _, item := range h.Items {
		if item.ID == id {
			return &item
		}
	}
	return nil
}

// search performs fuzzy search on history
func (h *History) search(query string) []ClipItem {
	query = strings.ToLower(query)
	var results []ClipItem

	for _, item := range h.Items {
		if strings.Contains(strings.ToLower(item.Content), query) {
			results = append(results, item)
		}
	}

	return results
}

// clear removes all history
func (h *History) clear() error {
	h.Items = nil
	return h.save()
}

// truncateDisplay truncates long content for display
func truncateDisplay(content string) string {
	// Replace newlines and tabs with spaces
	content = strings.ReplaceAll(content, "\n", " ")
	content = strings.ReplaceAll(content, "\t", " ")
	content = strings.ReplaceAll(content, "\r", " ")

	// Collapse multiple spaces
	for strings.Contains(content, "  ") {
		content = strings.ReplaceAll(content, "  ", " ")
	}

	content = strings.TrimSpace(content)

	if len(content) <= maxDisplayLength {
		return content
	}

	return content[:maxDisplayLength] + "..."
}

// formatTimestamp formats timestamp for display
func formatTimestamp(t time.Time) string {
	now := time.Now()
	
	if t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day() {
		return t.Format("15:04")
	}
	
	if t.Year() == now.Year() {
		return t.Format("Jan 02 15:04")
	}
	
	return t.Format("2006-01-02 15:04")
}

func printUsage() {
	fmt.Println(`snip - Clipboard history manager

Usage:
  snip              Show last copied item
  snip last         Show last copied item
  snip list         Show recent clips (last 20)
  snip list -n N    Show N recent clips
  snip search QUERY Fuzzy search history
  snip copy ID      Copy item with ID to clipboard
  snip clear        Clear clipboard history
  snip watch        Watch clipboard for changes (daemon mode)
  snip help         Show this help

Examples:
  snip list -n 50   Show last 50 clips
  snip search "todo" Search for clips containing "todo"
  snip copy 123     Copy item with ID 123 to clipboard`)
}

func main() {
	history, err := NewHistory()
	if err != nil {
		log.Fatalf("Failed to initialize history: %v", err)
	}

	args := os.Args[1:]

	// Handle empty args (show last item)
	if len(args) == 0 || (len(args) == 1 && args[0] == "last") {
		if len(history.Items) == 0 {
			fmt.Println("No clipboard history found")
			return
		}

		item := history.Items[0]
		fmt.Printf("[%d] %s\n%s\n", 
			item.ID, 
			formatTimestamp(item.Timestamp), 
			item.Content)
		return
	}

	command := args[0]

	switch command {
	case "help", "-h", "--help":
		printUsage()

	case "list":
		limit := defaultHistorySize
		
		// Parse -n flag
		if len(args) >= 3 && args[1] == "-n" {
			if n, err := strconv.Atoi(args[2]); err == nil && n > 0 {
				limit = n
			}
		}

		if len(history.Items) == 0 {
			fmt.Println("No clipboard history found")
			return
		}

		count := len(history.Items)
		if count > limit {
			count = limit
		}

		for i := 0; i < count; i++ {
			item := history.Items[i]
			fmt.Printf("[%d] %s %s\n", 
				item.ID, 
				formatTimestamp(item.Timestamp), 
				truncateDisplay(item.Content))
		}

	case "search":
		if len(args) < 2 {
			fmt.Println("Usage: snip search QUERY")
			os.Exit(1)
		}

		query := strings.Join(args[1:], " ")
		results := history.search(query)

		if len(results) == 0 {
			fmt.Printf("No results found for: %s\n", query)
			return
		}

		for _, item := range results {
			fmt.Printf("[%d] %s %s\n", 
				item.ID, 
				formatTimestamp(item.Timestamp), 
				truncateDisplay(item.Content))
		}

	case "copy":
		if len(args) < 2 {
			fmt.Println("Usage: snip copy ID")
			os.Exit(1)
		}

		id, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Printf("Invalid ID: %s\n", args[1])
			os.Exit(1)
		}

		item := history.getItem(id)
		if item == nil {
			fmt.Printf("No item found with ID: %d\n", id)
			os.Exit(1)
		}

		if err := clipboard.WriteText(item.Content); err != nil {
			fmt.Printf("Failed to copy to clipboard: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Copied item %d to clipboard\n", id)

	case "clear":
		if err := history.clear(); err != nil {
			fmt.Printf("Failed to clear history: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Clipboard history cleared")

	case "watch":
		fmt.Println("Watching clipboard for changes... (Press Ctrl+C to stop)")
		
		var lastContent string
		
		for {
			content, err := clipboard.ReadText()
			if err != nil {
				log.Printf("Error reading clipboard: %v", err)
				time.Sleep(1 * time.Second)
				continue
			}

			if content != lastContent && content != "" {
				if err := history.addItem(content); err != nil {
					log.Printf("Error saving to history: %v", err)
				} else {
					fmt.Printf("[%s] Saved: %s\n", 
						time.Now().Format("15:04:05"), 
						truncateDisplay(content))
				}
				lastContent = content
			}

			time.Sleep(500 * time.Millisecond)
		}

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}
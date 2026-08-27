package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/starefossen/falcon-watcher/db"
	"github.com/starefossen/falcon-watcher/parser"
)

const falconctl = "/Applications/Falcon.app/Contents/Resources/falconctl"

func main() {
	defaultDBDir := filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "falcon-watcher")
	defaultDBPath := filepath.Join(defaultDBDir, "falcon_watcher.db")
	
	mode := flag.String("mode", "ui", "Run mode: 'ui', 'daemon', or 'query'")
	dbPath := flag.String("db", defaultDBPath, "Path to SQLite database")
	interval := flag.Int("interval", 300, "Polling interval in seconds (for daemon mode)")
	limit := flag.Int("limit", 10, "Number of recent records to fetch (for query mode)")
	flag.Parse()

	// Ensure the database directory exists
	/* #nosec G703 */
	if err := os.MkdirAll(filepath.Dir(*dbPath), 0750); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}

	// Initialize database
	database, err := db.InitDB(*dbPath)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	switch *mode {
	case "daemon":
		/* #nosec G706 */
		log.Printf("Starting Falcon Watcher daemon. Logging to %s every %d seconds", *dbPath, *interval)
		runDaemon(database, *interval)
	case "query":
		runQuery(database, *limit)
	default:
		/* #nosec G706 */
		log.Printf("Starting UI mode. Logging to %s", *dbPath)
		runUI(database)
	}
}

func runQuery(database *db.Database, limit int) {
	fmt.Printf("Fetching last %d records...\n", limit)
	results, err := database.ReadRecentStats(limit)
	if err != nil {
		log.Fatalf("Error querying database: %v", err)
	}
	if len(results) == 0 {
		fmt.Println("No records found.")
		return
	}
	for _, res := range results {
		fmt.Println(res)
	}
}

func runDaemon(database *db.Database, interval int) {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	// Run once immediately
	recordStats(database)

	for range ticker.C {
		recordStats(database)
	}
}

func recordStats(database *db.Database) {
	statsCmd := exec.Command("sudo", "-n", falconctl, "stats")
	statsOut, err := statsCmd.Output()
	if err != nil {
		log.Printf("Error collecting stats (ensure visudo is configured for NOPASSWD): %v", err)
		return
	}

	stats := parser.Parse(string(statsOut))
	cpu, rss := getResourceUsage()
	err = database.InsertStats(stats, cpu, rss)
	if err != nil {
		log.Printf("Error inserting stats to db: %v", err)
	}
}

func runUI(database *db.Database) {
	for {
		fmt.Print("\033[H\033[2J") // Clear screen
		fmt.Println("==========================================")
		fmt.Println("🦅 CrowdStrike Falcon Live Watcher (Go)")
		fmt.Printf("⌚ Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
		fmt.Println("==========================================")
		fmt.Println()

		printResourceUsage()

		fmt.Println("--- 📊 Live Statistics ---")
		statsCmd := exec.Command("sudo", "-n", falconctl, "stats")
		statsOut, err := statsCmd.Output()
		
		if err != nil {
			fmt.Println("⚠️ Error running stats. Did you configure visudo for NOPASSWD?")
		} else {
			stats := parser.Parse(string(statsOut))
			fmt.Printf("Executions Inspected : %d (Drops: %d)\n", stats.AuthExecCount, stats.ESDrops)
			fmt.Printf("Network Conns (1m)   : %d\n", stats.NetworkConnections)
			fmt.Printf("Processes Killed     : %d\n", stats.Kills)
			fmt.Printf("Files Scanned        : %d\n", stats.FilesScanned)
			fmt.Printf("PR2 Events (1m)      : %d\n", stats.PR2Events1m)
			
			cpu, rss := getResourceUsage()
			_ = database.InsertStats(stats, cpu, rss)
		}

		fmt.Println("\n==========================================")
		fmt.Println("🔄 Updating every 5 seconds... (Press Ctrl+C to quit)")
		time.Sleep(5 * time.Second)
	}
}

func getResourceUsage() (float64, int) {
	pidCmd := exec.Command("pgrep", "-f", "com.crowdstrike.falcon.Agent")
	pidOut, err := pidCmd.Output()
	if err != nil {
		return 0.0, 0
	}
	
	pid := strings.TrimSpace(string(pidOut))
	
	// Try sudo first to read protected System Extension memory, fallback to normal ps
	/* #nosec G204 */
	psCmd := exec.Command("sudo", "-n", "ps", "-p", pid, "-o", "%cpu,rss")
	psOut, err := psCmd.Output()
	if err != nil {
		/* #nosec G204 */
		psCmd = exec.Command("ps", "-p", pid, "-o", "%cpu,rss")
		psOut, err = psCmd.Output()
		if err != nil {
			return 0.0, 0
		}
	}

	lines := strings.Split(strings.TrimSpace(string(psOut)), "\n")
	if len(lines) < 2 {
		return 0.0, 0
	}

	parts := strings.Fields(lines[1])
	if len(parts) >= 2 {
		var cpu float64
		var rss int
		_, _ = fmt.Sscanf(parts[0], "%f", &cpu)
		_, _ = fmt.Sscanf(parts[1], "%d", &rss)
		return cpu, rss
	}
	return 0.0, 0
}

func printResourceUsage() {
	fmt.Println("--- 💻 Resource Usage ---")
	pidCmd := exec.Command("pgrep", "-f", "com.crowdstrike.falcon.Agent")
	pidOut, err := pidCmd.Output()
	if err != nil {
		fmt.Println("Falcon Agent process not found.")
		fmt.Println()
		return
	}
	
	pid := strings.TrimSpace(string(pidOut))
	
	/* #nosec G204 */
	psCmd := exec.Command("sudo", "-n", "ps", "-p", pid, "-o", "%cpu,%mem,rss,comm")
	psOut, err := psCmd.Output()
	if err != nil {
		/* #nosec G204 */
		psCmd = exec.Command("ps", "-p", pid, "-o", "%cpu,%mem,rss,comm")
		psOut, _ = psCmd.Output()
	}
	
	psStr := strings.ReplaceAll(string(psOut), "com.crowdstrike.falcon.Agent.systemextension/Contents/MacOS/com.crowdstrike.falcon.Agent", "FalconAgent")
	fmt.Print(psStr)
	fmt.Println()
}

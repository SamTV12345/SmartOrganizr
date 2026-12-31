package tests

import (
	"api_go/config"
	"api_go/logger"
	"api_go/platform/database"
	"api_go/routers"
	"api_go/wiring"
	"context"
	"database/sql"

	"github.com/gofiber/fiber/v3"
	mysql2 "github.com/testcontainers/testcontainers-go/modules/mysql"
	"log"
	"net"
	"net/http"
	"os"
	"testing"
	"time"
)

func init() {

}

func TestMain(m *testing.M) {
	// Setup vor allen Tests
	code := m.Run() // Führt alle Tests aus

	// Teardown nach allen Tests
	if mysqlInstance != nil {
		mysqlInstance.Terminate(context.Background())
	}

	os.Exit(code) // Beendet das Testprogramm mit dem entsprechenden Statuscode
}

var mysqlInstance *mysql2.MySQLContainer = nil

// resolveMySQLEndpoint returns a host:port pair that actually speaks MySQL.
//
// On Docker (including CI) that is the published port on the Docker host. On
// Apple's `container` runtime — usable via socktainer's Docker API — published
// ports accept the TCP connection but never forward any bytes, while the
// container's own IP is fully reachable from the host. Rather than requiring an
// environment switch, we probe the mapped port for MySQL's server greeting
// (MySQL speaks first) and fall back to the container IP with the internal port.
func resolveMySQLEndpoint(ctx context.Context) (string, int) {
	host, err := mysqlInstance.Host(ctx)
	if err != nil {
		panic(err)
	}
	mapped, err := mysqlInstance.MappedPort(ctx, "3306")
	if err == nil && greets(host, mapped.Port()) {
		return host, int(mapped.Num())
	}

	containerIP, ipErr := mysqlInstance.ContainerIP(ctx)
	if ipErr != nil || containerIP == "" {
		if err != nil {
			panic(err)
		}
		// No container IP to fall back to: keep the mapped port so the failure
		// surfaces as a database error rather than as a nil-pointer panic.
		return host, int(mapped.Num())
	}
	log.Printf("mapped MySQL port is not forwarding; using the container IP %s:3306 instead", containerIP)
	return containerIP, 3306
}

// greets reports whether the endpoint sends data unprompted, which a live MySQL
// server does immediately (the initial handshake packet).
func greets(host, port string) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 3*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return false
	}
	buf := make([]byte, 1)
	n, err := conn.Read(buf)
	return err == nil && n == 1
}

// testDB lets tests write what no request can, such as what other users do, and look at
// what is really stored.
var testDB *sql.DB

// testApp are the contexts behind the API, for what cannot be seen through it, such as
// the news of other users.
var testApp wiring.App

func execSQL(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := testDB.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func rowExists(t *testing.T, query string, args ...any) bool {
	t.Helper()
	var one int
	err := testDB.QueryRow(query, args...).Scan(&one)
	if err != nil && err != sql.ErrNoRows {
		t.Fatalf("%s: %v", query, err)
	}
	return err == nil
}

func setSection(t *testing.T, club, user, section string, leads bool) {
	t.Helper()
	execSQL(t, "UPDATE club_participant SET section_fk = ?, section_leader = ? WHERE club_id = ? AND user_id = ?", section, leads, club, user)
}

// giveAnswer answers an invitation for somebody else.
func giveAnswer(t *testing.T, event, user, status, reason string) {
	t.Helper()
	execSQL(t, `INSERT INTO club_event_response (event_id, user_id, status, reason) VALUES (?, ?, ?, NULLIF(?, ''))
		ON DUPLICATE KEY UPDATE status = VALUES(status), reason = VALUES(reason)`, event, user, status, reason)
}

// outside stands in for networks and other servers. See useReader.
var outside wiring.Outside

func SetupTest(t *testing.T) *fiber.App {
	ctx := context.Background()
	if mysqlInstance == nil {
		var err error
		mysqlInstance, err = mysql2.Run(ctx, "mysql:lts")
		if err != nil {
			panic(err)
		}
	}
	host, dbPort := resolveMySQLEndpoint(ctx)
	var appconfig = config.AppConfig{
		Database: config.AppConfigDatabase{
			Database: "test",
			Host:     host,
			Port:     dbPort,
			Password: "test",
			User:     "test",
		},
		Port: 999,
		App: config.AppParameters{
			URL: "http://localhost:999",
		},
		AI: config.AppConfigAI{
			Token:   os.Getenv("SMARTORGANIZR_AI_TOKEN"),
			BaseURL: "https://api.mistral.ai/v1",
			Model:   "pixtral-12b-2409",
		},
	}

	testDB = database.Open(appconfig.Database)
	setupLogger := logger.SetupLogger()
	testApp = wiring.New(testDB, outside, appconfig, setupLogger)
	var app = routers.SetupRouter(testApp, appconfig, setupLogger)
	var syncUser, _ = http.NewRequest("PUT", "http://localhost/api/v1/users/", nil)
	app.Test(syncUser)
	if app == nil {
		t.Fatalf("failed to setup router")
	}

	t.Cleanup(func() {
		testDB.Exec("SET FOREIGN_KEY_CHECKS = 0;")
		for _, table := range []string{
			"note_in_concert",
			"concert",
			"elements",
			"authors",
			"user",
			"push_subscription",
			"push_key",
			"note_score",
			"inventory_sighting",
			"inventory_sweep",
			"mappe_tag",
			"club_absence",
			"club_poll_vote",
			"club_poll_option",
			"club_poll",
			"club_equipment_loan",
			"club_equipment",
			"club_section",
			"club_file",
			"club_pinboard_post",
			"club_chat_message",
			"club_chat",
			"club_invitation",
			"club_participant",
			"clubs",
			"ai_chat_message",
			"ai_chat_session",
		} {
			testDB.Exec("DELETE FROM " + table)
		}
		testDB.Exec("SET FOREIGN_KEY_CHECKS = 1;")
		// Every test opens its own pool; left open, they add up to more than
		// MySQL's connection limit.
		testDB.Close()
	})

	return app
}

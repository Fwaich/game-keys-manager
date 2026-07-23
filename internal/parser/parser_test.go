package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Fwaich/game-keys-manager/internal/models"
)

// ============================================================
//  Helpers
// ============================================================

func createTempFile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "keys.txt")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	return path
}

func assertGameKeysEqual(t *testing.T, got, want *models.GameKeys) {
	t.Helper()

	if got.Title != want.Title {
		t.Errorf("Title: got %q, expected %q", got.Title, want.Title)
	}
	if got.Platform != want.Platform {
		t.Errorf("Platform: got %q, expected %q", got.Platform, want.Platform)
	}
	if got.Region != want.Region {
		t.Errorf("Region: got %q, expected %q", got.Region, want.Region)
	}

	if len(got.CDKeys) != len(want.CDKeys) {
		t.Fatalf("длина CDKeys: got %d, expected %d", len(got.CDKeys), len(want.CDKeys))
	}
	for i := range got.CDKeys {
		if got.CDKeys[i] != want.CDKeys[i] {
			t.Errorf("CDKeys[%d]: got %q, expected %q", i, got.CDKeys[i], want.CDKeys[i])
		}
	}
}

// ============================================================
//  Tests for ParseFromTXT – succesful scenarios
// ============================================================

func TestParseFromTXT_Success(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    *models.GameKeys
	}{
		{
			name: "standard file with 3 keys",
			content: "KEY01-KEY01-KEY01 - Cyberpunk 2077 Steam RU\n" +
				"KEY02-KEY02-KEY02 - Cyberpunk 2077 Steam RU\n" +
				"KEY03-KEY03-KEY03 - Cyberpunk 2077 Steam RU",
			want: &models.GameKeys{
				GameInfo: models.GameInfo{
					Title:    "Cyberpunk 2077",
					Platform: "Steam",
					Region:   "RU",
				},
				CDKeys: []string{
					"KEY01-KEY01-KEY01",
					"KEY02-KEY02-KEY02",
					"KEY03-KEY03-KEY03",
				},
			},
		},
		{
			name: "game name contains a few words",
			content: "KEY01-KEY01-KEY01 - The Witcher 3 Wild Hunt GOG US\n" +
				"KEY02-KEY02-KEY02 - The Witcher 3 Wild Hunt GOG US",
			want: &models.GameKeys{
				GameInfo: models.GameInfo{
					Title:    "The Witcher 3 Wild Hunt",
					Platform: "GOG",
					Region:   "US",
				},
				CDKeys: []string{"KEY01-KEY01-KEY01", "KEY02-KEY02-KEY02"},
			},
		},
		{
			name: "first line contains key, game info is extracted from it",
			content: "KEY01-KEY01-KEY01 - GameName Platform Region\n" +
				"KEY02-KEY02-KEY02 - GameName Platform Region",
			want: &models.GameKeys{
				GameInfo: models.GameInfo{
					Title:    "GameName",
					Platform: "Platform",
					Region:   "Region",
				},
				CDKeys: []string{"KEY01-KEY01-KEY01", "KEY02-KEY02-KEY02"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTempFile(t, tt.content)
			got, err := ParseFromTXT(path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertGameKeysEqual(t, got, tt.want)
		})
	}
}

// ============================================================
//  Tests for ParseFromTXT – scenarios with errrors
// ============================================================

func TestParseFromTXT_Errors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "empty line",
			content: "KEY01-KEY01-KEY01 - Game\n\nKEY2 - Game",
			wantErr: true,
		},
		{
			name:    "missing separator ' - '",
			content: "KEY01-KEY01-KEY01 Game",
			wantErr: true,
		},
		{
			name:    "not enough words after separator",
			content: "KEY01-KEY01-KEY01 - OnlyOneWord",
			wantErr: true,
		},
		{
			name:    "empty key",
			content: " - Game Platform Region",
			wantErr: true,
		},
		{
			name:    "empty file",
			content: "",
			wantErr: true,
		},
		{
			name:    "Key with extra spaces",
			content: "  KEY01-KEY01-KEY01  - Game Steam RU",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTempFile(t, tt.content)
			_, err := ParseFromTXT(path)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, expected error = %v", err, tt.wantErr)
			}
		})
	}
}

// ============================================================
//  Tests for ParseFromTXT – edge cases
// ============================================================

func TestParseFromTXT_EdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    *models.GameKeys
	}{
		{
			name: "game name contains different special symbols",
			content: "KEY01-KEY01-KEY01 - Star Wars - Jedi: Fallen Order Steam EU\n" +
				"KEY02-KEY02-KEY02 - Star Wars - Jedi Fallen: Order Steam EU",
			want: &models.GameKeys{
				GameInfo: models.GameInfo{
					Title:    "Star Wars - Jedi: Fallen Order",
					Platform: "Steam",
					Region:   "EU",
				},
				CDKeys: []string{"KEY01-KEY01-KEY01", "KEY02-KEY02-KEY02"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTempFile(t, tt.content)
			got, err := ParseFromTXT(path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertGameKeysEqual(t, got, tt.want)
		})
	}
}

// ============================================================
//  Test for getKeysInfo - helper for ParseFromTXT
// ============================================================

func TestGetKeysInfo(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		want      models.GameInfo
		wantError bool
	}{
		{
			name:      "normal case",
			line:      "Cyberpunk 2077 Steam RU",
			want:      models.GameInfo{Title: "Cyberpunk 2077", Platform: "Steam", Region: "RU"},
			wantError: false,
		},
		{
			name:      "game name with special symbols",
			line:      "Star Wars - Jedi: Fallen Order Origin US",
			want:      models.GameInfo{Title: "Star Wars - Jedi: Fallen Order", Platform: "Origin", Region: "US"},
			wantError: false,
		},
		{
			name:      "Only one word (error)",
			line:      "OnlyOne",
			want:      models.GameInfo{},
			wantError: true,
		},
		{
			name:      "empty line",
			line:      "",
			want:      models.GameInfo{},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getKeysInfo(tt.line)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("getKeysInfo() = %+v, expected %+v", got, tt.want)
			}
		})
	}
}

// ============================================================
//  Tests for missing file
// ============================================================

func TestParseFromTXT_FileNotFound(t *testing.T) {
	_, err := ParseFromTXT("/path/that/doesnt/exist.txt")
	if err == nil {
		t.Error("expected error if file missing, got nil")
	}
}

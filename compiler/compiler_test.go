package compiler

import (
	"testing"

	"github.com/antlr4-go/antlr/v4"
)

type compileTestCase struct {
	name        string
	input       string
	expected    string
	expectedErr string
}

func TestCompile(t *testing.T) {
	testCases := []compileTestCase{
		{
			name:  "Simple player summary",
			input: "show kills for player ben",
			expected: "SELECT SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN players ON game_player_stats.player_id = players.id \n" +
				"WHERE players.name = 'ben'\n" +
				"GROUP BY players.name",
		},
		{
			name:  "Team summary with BY player and HAVING filter",
			input: "show average damage, kills for team ic by player where kills > 5",
			expected: "SELECT players.name as player, ROUND(AVG(damage), 2), SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY teams.name, players.name\n" +
				"HAVING SUM(kills) > 5",
		},
		{
			name:  "Team summary with game-scoped WHERE",
			input: "show kills for team ic where g:damage > 500",
			expected: "WITH qualified_games as (SELECT games.id as game_id FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY games.id\n" +
				"HAVING SUM(damage) > 500)\n" +
				"SELECT SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY teams.name",
		},
		{
			name:  "Team summary with compound game-scoped WHERE",
			input: "show kills for team ic where g:damage > 500 and g:kills >= 8",
			expected: "WITH qualified_games as (SELECT games.id as game_id FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY games.id\n" +
				"HAVING SUM(damage) > 500 AND SUM(kills) >= 8)\n" +
				"SELECT SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY teams.name",
		},
		{
			name:  "Mixed WHERE with game scope and summary filter",
			input: "show kills for team ic where g:damage > 500 and kills > 5",
			expected: "WITH qualified_games as (SELECT games.id as game_id FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY games.id\n" +
				"HAVING SUM(damage) > 500)\n" +
				"SELECT SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY teams.name\n" +
				"HAVING SUM(kills) > 5",
		},
		{
			name:  "Game grain with BY game",
			input: "show kills for team ic by game",
			expected: "WITH numbered_games as (SELECT games.id as game_id, games.played_at, games.team_id, DENSE_RANK() OVER(ORDER BY games.played_at NULLS FIRST, games.team_sort_order, games.id) as game_number FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY games.id)\n" +
				"SELECT numbered_games.game_number, SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY teams.name, games.id, numbered_games.game_number\n" +
				"ORDER BY numbered_games.game_number",
		},
		{
			name:  "Stat grain with OR in WHERE",
			input: "show kills for team ic by player, game where kills > 5 or damage < 100",
			expected: "WITH numbered_games as (SELECT games.id as game_id, games.played_at, games.team_id, DENSE_RANK() OVER(ORDER BY games.played_at NULLS FIRST, games.team_sort_order, games.id) as game_number FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id \n" +
				"WHERE teams.name = 'Isaac, Cody'\n" +
				"GROUP BY games.id)\n" +
				"SELECT numbered_games.game_number, players.name as player, kills\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id \n" +
				"WHERE teams.name = 'Isaac, Cody' AND (kills > 5 OR damage < 100)\n" +
				"ORDER BY numbered_games.game_number",
		},
		{
			name:  "Named expression in SHOW",
			input: "show (damage / kills) damagePerKill for player ben",
			expected: "SELECT SUM(damage) / SUM(kills) as damagePerKill\n" +
				"FROM game_player_stats INNER JOIN players ON game_player_stats.player_id = players.id \n" +
				"WHERE players.name = 'ben'\n" +
				"GROUP BY players.name",
		},
		{
			name:  "Player scope in SHOW",
			input: "show ben:kills, cody:average damage for team icb",
			expected: "SELECT SUM(CASE WHEN players.name = 'ben' THEN kills ELSE 0 END), ROUND(AVG(CASE WHEN players.name = 'cody' THEN damage ELSE null END), 2)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id \n" +
				"WHERE teams.name = 'Isaac, Cody, Ben'\n" +
				"GROUP BY teams.name",
		},
		{
			name:  "Player scope in WHERE",
			input: "show kills for team icb where ben:kills > 10",
			expected: "SELECT SUM(kills)\n" +
				"FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id \n" +
				"WHERE teams.name = 'Isaac, Cody, Ben'\n" +
				"GROUP BY teams.name\n" +
				"HAVING SUM(CASE WHEN players.name = 'ben' THEN kills ELSE 0 END) > 10",
		},
		{
			name:        "Analyzer error on aggregate in scalar statement",
			input:       "show average kills for player ben by game",
			expectedErr: "line 1 : char 41 - error: Cannot use aggregate functions in a scalar statement!",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			input := antlr.NewInputStream(testCase.input)
			got, err := Compile(input)

			if testCase.expectedErr == "" && err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}

			if testCase.expectedErr != "" {
				if err == nil {
					t.Fatalf("Expected error: %v, Got: nil", testCase.expectedErr)
				}
				if err.Error() != testCase.expectedErr {
					t.Fatalf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
				return
			}

			if got != testCase.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", testCase.expected, got)
			}
		})
	}
}

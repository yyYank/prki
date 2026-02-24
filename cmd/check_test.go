package cmd

import "testing"

// サイズが閾値以下かつ複雑度が「高」でないグループはpassを返すことを検証する
// TotalLines = (50+30) + (20+10) = 110 で閾値200以下、Complexity合計 = 15 で「低」
func TestCheckGroup_Pass(t *testing.T) {
	g := FileGroup{
		Name: "Core Business Logic",
		Files: []FileChange{
			{Path: "cmd/foo.go", LinesAdded: 50, LinesDeleted: 30, Complexity: 10},
			{Path: "cmd/bar.go", LinesAdded: 20, LinesDeleted: 10, Complexity: 5},
		},
	}

	result := checkGroup(g, 200)

	if result.pass != true {
		t.Errorf("expected pass=true, got pass=false")
	}
	if result.group.Name != "Core Business Logic" {
		t.Errorf("expected group name 'Core Business Logic', got %q", result.group.Name)
	}
}

// サイズが閾値を超えるグループはfailを返し、理由が設定されることを検証する
// TotalLines = (150+100) + (80+70) = 400 で閾値200を超過
func TestCheckGroup_FailSize(t *testing.T) {
	g := FileGroup{
		Name: "Core Business Logic",
		Files: []FileChange{
			{Path: "cmd/foo.go", LinesAdded: 150, LinesDeleted: 100, Complexity: 10},
			{Path: "cmd/bar.go", LinesAdded: 80, LinesDeleted: 70, Complexity: 5},
		},
	}

	result := checkGroup(g, 200)

	if result.pass != false {
		t.Errorf("expected pass=false, got pass=true")
	}
	if result.reason == "" {
		t.Errorf("expected a reason for failure, got empty string")
	}
}

// サイズは閾値以下だが、複雑度が「高」（Complexity合計 >= 100）のグループはfailを返すことを検証する
// TotalLines = (30+20) + (10+5) = 65 で閾値500以下だが、Complexity合計 = 110 で「高」
func TestCheckGroup_FailComplexity(t *testing.T) {
	g := FileGroup{
		Name: "Core Business Logic",
		Files: []FileChange{
			{Path: "cmd/foo.go", LinesAdded: 30, LinesDeleted: 20, Complexity: 60},
			{Path: "cmd/bar.go", LinesAdded: 10, LinesDeleted: 5, Complexity: 50},
		},
	}

	result := checkGroup(g, 500)

	if result.pass != false {
		t.Errorf("expected pass=false, got pass=true")
	}
	if result.reason == "" {
		t.Errorf("expected a reason for failure, got empty string")
	}
}

// 複数グループがすべて閾値以下・低複雑度の場合、全グループがpassを返すことを検証する
func TestCheckGroups_AllPass(t *testing.T) {
	groups := []FileGroup{
		{
			Name: "Infrastructure",
			Files: []FileChange{
				{Path: "config.yaml", LinesAdded: 10, LinesDeleted: 5, Complexity: 3},
			},
		},
		{
			Name: "Tests",
			Files: []FileChange{
				{Path: "foo_test.go", LinesAdded: 30, LinesDeleted: 10, Complexity: 5},
			},
		},
	}

	results := checkGroups(groups, 200)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	for _, r := range results {
		if !r.pass {
			t.Errorf("expected all groups to pass, but %q failed: %s", r.group.Name, r.reason)
		}
	}
}

// 複数グループのうち一部がサイズ超過でfailし、残りがpassすることを検証する
// Small Group: TotalLines = 15 で閾値200以下 → pass
// Large Group: TotalLines = 500 で閾値200超過 → fail
func TestCheckGroups_SomeFail(t *testing.T) {
	groups := []FileGroup{
		{
			Name: "Small Group",
			Files: []FileChange{
				{Path: "small.go", LinesAdded: 10, LinesDeleted: 5, Complexity: 3},
			},
		},
		{
			Name: "Large Group",
			Files: []FileChange{
				{Path: "big.go", LinesAdded: 300, LinesDeleted: 200, Complexity: 10},
			},
		},
	}

	results := checkGroups(groups, 200)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if !results[0].pass {
		t.Errorf("expected first group to pass")
	}
	if results[1].pass {
		t.Errorf("expected second group to fail")
	}
}

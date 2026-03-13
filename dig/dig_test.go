package dig

import (
	"testing"
)

// ============ 测试代码 ============

func TestDig_Basic(t *testing.T) {
	err := BasicExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Options(t *testing.T) {
	err := OptionsExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Group(t *testing.T) {
	err := GroupExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Optional(t *testing.T) {
	err := OptionalExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Full(t *testing.T) {
	err := FullExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Visualize(t *testing.T) {
	err := VisualizeDependencies()
	if err != nil {
		t.Fatal(err)
	}
}

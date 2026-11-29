package vesktop

import (
	"fmt"
	"testing"

	"JacquesFernandes/omarchy_theme_hook_go/themed"
)

func TestCreateVesktopTheme(t *testing.T) {
	createdThemePath, err := CreateVesktopTheme(themed.CatppuccinThemeMap)
	if err != nil {
		t.Fatal("Creating Vesktop Theme failed with:", err)
	}

	fmt.Println("Vekstop Theme path created at:", createdThemePath)
}

func TestUpdateVesktopTheme(t *testing.T) {
	createdThemePath, err := CreateVesktopTheme(themed.CatppuccinThemeMap)
	if err != nil {
		t.Fatal("Creating Vesktop Theme failed with:", err)
	}

	err = UpdateVesktopTheme(createdThemePath)
	if err != nil {
		t.Fatal("Unexpected error when updating Vesktop Theme File:", err)
	}
}

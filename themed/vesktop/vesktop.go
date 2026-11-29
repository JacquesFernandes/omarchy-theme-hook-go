package vesktop

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
	"time"

	"JacquesFernandes/omarchy_theme_hook_go/fileutils"
	"JacquesFernandes/omarchy_theme_hook_go/themed"
)

func getVencordThemeFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// Evaluates to "~/.config/vesktop/themes/vencord.theme.css"
	return filepath.Join(homeDir, ".config", "vesktop", "themes", "vencord.theme.css"), nil
}

// CreateVesktopTheme generates the CSS from a template and writes it a temp-file using data in themeMap
// This then returns the path to the generated temp-file if successful
func CreateVesktopTheme(themeMap themed.ThemeMap) (string, error) {
	vesktopTemplate, err := template.New("vesktop").Parse(templateCSSRules)
	if err != nil {
		return "", fmt.Errorf("error creating Vesktop template: %w", err)
	}

	outputTempFile, err := fileutils.CreateTempProjectFile("themed", "vencord.theme.css")
	if err != nil {
		return "", fmt.Errorf("error creating outputTempFile: %w", err)
	}
	defer outputTempFile.Close()

	err = vesktopTemplate.Execute(outputTempFile, themeMap)
	if err != nil {
		return "", fmt.Errorf("error executing template: %w", err)
	}

	return outputTempFile.Name(), nil
}

func UpdateVesktopTheme(newThemeFilePath string) error {
	vencordThemeFilePath, err := getVencordThemeFilePath()
	if err != nil {
		return err
	}

	backupFileName := fmt.Sprintf("%s.%d.bkup", vencordThemeFilePath, time.Now().Unix())
	err = fileutils.CopyFile(vencordThemeFilePath, backupFileName)
	if err != nil {
		return err
	}

	copiedNewThemeFilePath := vencordThemeFilePath + ".new"
	err = fileutils.CopyFile(newThemeFilePath, copiedNewThemeFilePath)
	if err != nil {
		return err
	}

	err = os.Remove(vencordThemeFilePath)
	if err != nil {
		return err
	}

	err = os.Rename(copiedNewThemeFilePath, vencordThemeFilePath)
	if err != nil {
		return err
	}

	return nil
}

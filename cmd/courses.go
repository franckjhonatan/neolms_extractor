package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/franckjhonatan/neolms_extractor/internal/client"
	"github.com/franckjhonatan/neolms_extractor/internal/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var coursesCmd = &cobra.Command{
	Use:   "courses",
	Short: "Listar cursos disponibles",
	Long: `Lista todos los cursos a los que tienes acceso en NeoLMS.

Ejemplo:
  neolms_extractor courses
  neolms_extractor courses --active-only`,
	RunE: runCourses,
}

func init() {
	rootCmd.AddCommand(coursesCmd)

	coursesCmd.Flags().BoolP("active-only", "a", false, "Mostrar solo cursos activos")
	coursesCmd.Flags().StringP("file", "f", "", "Guardar salida en archivo")
}

func runCourses(cmd *cobra.Command, args []string) error {
	activeOnly, _ := cmd.Flags().GetBool("active-only")
	outputFile, _ := cmd.Flags().GetString("file")

	baseURL := viper.GetString("url")
	token := viper.GetString("token")

	if baseURL == "" || token == "" {
		return fmt.Errorf("URL y token son requeridos")
	}

	c := client.New(baseURL, token)

	courses, err := c.GetCourses(activeOnly)
	if err != nil {
		return fmt.Errorf("error obteniendo cursos: %w", err)
	}

	output := formatCoursesOutput(courses, viper.GetString("output"))

	if outputFile != "" {
		return os.WriteFile(outputFile, []byte(output), 0644)
	}

	fmt.Println(output)
	return nil
}

func formatCoursesOutput(courses []models.Course, format string) string {
	switch format {
	case "csv":
		csv := "id,name,code,status\n"
		for _, c := range courses {
			csv += fmt.Sprintf("%d,%s,%s,%s\n", c.ID, c.Name, c.Code, c.Status)
		}
		return csv
	case "table":
		table := fmt.Sprintf("%-10s %-50s %-15s %-10s\n", "ID", "NAME", "CODE", "STATUS")
		table += fmt.Sprintf("%s\n", "─────────────────────────────────────────────────────────────────────────────────────")
		for _, c := range courses {
			name := c.Name
			if len(name) > 48 {
				name = name[:45] + "..."
			}
			table += fmt.Sprintf("%-10d %-50s %-15s %-10s\n", c.ID, name, c.Code, c.Status)
		}
		return table
	default:
		data, _ := json.MarshalIndent(courses, "", "  ")
		return string(data)
	}
}

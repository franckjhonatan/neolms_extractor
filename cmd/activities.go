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

var activitiesCmd = &cobra.Command{
	Use:   "activities",
	Short: "Extraer actividades de un curso",
	Long: `Extrae todas las actividades de un curso específico en NeoLMS.

Ejemplo:
  neolms_extractor activities --course-id 12345
  neolms_extractor activities --course-id 12345 --output csv`,
	RunE: runActivities,
}

func init() {
	rootCmd.AddCommand(activitiesCmd)

	activitiesCmd.Flags().IntP("course-id", "c", 0, "ID del curso (requerido)")
	activitiesCmd.Flags().StringP("type", "T", "", "Filtrar por tipo de actividad (assignment, quiz, discussion)")
	activitiesCmd.Flags().BoolP("include-grades", "g", false, "Incluir calificaciones")
	activitiesCmd.Flags().StringP("file", "f", "", "Guardar salida en archivo")

	activitiesCmd.MarkFlagRequired("course-id")
}

func runActivities(cmd *cobra.Command, args []string) error {
	courseID, _ := cmd.Flags().GetInt("course-id")
	activityType, _ := cmd.Flags().GetString("type")
	includeGrades, _ := cmd.Flags().GetBool("include-grades")
	outputFile, _ := cmd.Flags().GetString("file")

	baseURL := viper.GetString("url")
	token := viper.GetString("token")

	if baseURL == "" || token == "" {
		return fmt.Errorf("URL y token son requeridos. Usa --url y --token o configura el archivo .neolms_extractor.yaml")
	}

	c := client.New(baseURL, token)

	activities, err := c.GetActivities(courseID, activityType)
	if err != nil {
		return fmt.Errorf("error obteniendo actividades: %w", err)
	}

	if includeGrades {
		for i := range activities {
			grades, err := c.GetActivityGrades(activities[i].ID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: no se pudieron obtener calificaciones para actividad %d: %v\n", activities[i].ID, err)
				continue
			}
			activities[i].Grades = grades
		}
	}

	output := formatOutput(activities, viper.GetString("output"))

	if outputFile != "" {
		return os.WriteFile(outputFile, []byte(output), 0644)
	}

	fmt.Println(output)
	return nil
}

func formatOutput(activities []models.Activity, format string) string {
	switch format {
	case "csv":
		return formatCSV(activities)
	case "table":
		return formatTable(activities)
	default:
		return formatJSON(activities)
	}
}

func formatJSON(activities []models.Activity) string {
	data, _ := json.MarshalIndent(activities, "", "  ")
	return string(data)
}

func formatCSV(activities []models.Activity) string {
	csv := "id,name,type,due_date,max_score\n"
	for _, a := range activities {
		csv += fmt.Sprintf("%d,%s,%s,%s,%d\n", a.ID, a.Name, a.Type, a.DueDate, a.MaxScore)
	}
	return csv
}

func formatTable(activities []models.Activity) string {
	table := fmt.Sprintf("%-10s %-40s %-15s %-20s %-10s\n", "ID", "NAME", "TYPE", "DUE DATE", "MAX SCORE")
	table += fmt.Sprintf("%s\n", "─────────────────────────────────────────────────────────────────────────────────────────────────")
	for _, a := range activities {
		name := a.Name
		if len(name) > 38 {
			name = name[:35] + "..."
		}
		table += fmt.Sprintf("%-10d %-40s %-15s %-20s %-10d\n", a.ID, name, a.Type, a.DueDate, a.MaxScore)
	}
	return table
}

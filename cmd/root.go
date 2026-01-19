package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "neolms_extractor",
	Short: "Extractor de actividades de NeoLMS",
	Long: `neolms_extractor es una herramienta CLI para extraer datos de actividades
desde el sistema de gestión de aprendizaje NeoLMS.

Permite extraer:
  - Actividades y tareas
  - Calificaciones
  - Participación de estudiantes
  - Recursos del curso`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.neolms_extractor.yaml)")
	rootCmd.PersistentFlags().StringP("url", "u", "", "URL base de NeoLMS")
	rootCmd.PersistentFlags().StringP("token", "t", "", "Token de autenticación")
	rootCmd.PersistentFlags().StringP("output", "o", "json", "Formato de salida (json, csv, table)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Modo verbose para debugging")

	viper.BindPFlag("url", rootCmd.PersistentFlags().Lookup("url"))
	viper.BindPFlag("token", rootCmd.PersistentFlags().Lookup("token"))
	viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".neolms_extractor")
	}

	viper.SetEnvPrefix("NEOLMS")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}

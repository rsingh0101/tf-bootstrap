/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// TemplateData holds the data to be passed to the templates
type TemplateData struct {
	// Basic project info
	ProjectName string
	ProjectID   string
	Provider    string
	ModuleType  string

	// Storage configuration
	Storage           bool
	StorageName       string
	StorageLocation   string
	StorageVersioning bool

	// Network configuration
	Network     bool
	NetworkName string
	Region      string
	Zone        string

	// Terraform configuration
	TerraformVersion string
	ProviderVersion  string

	// Backend configuration
	BackendType   string
	BackendBucket string
	BackendPrefix string
	BackendRegion string

	// Module flags
	EnableCompute    bool
	EnableDatabase   bool
	EnableMonitoring bool
	EnableIAM        bool
	EnableSecurity   bool
	EnableGKE        bool

	// Labels and tags
	Labels map[string]string
	Tags   []string

	// Additional variables
	BillingAccount string
	OrganizationID string
	FolderID       string

	// API activation
	ActivateAPIs []string

	// Custom template directory
	CustomTemplateDir string

	// Output directory
	OutputDir string
}

// parseLabels parses a comma-separated string of key=value pairs into a map
func parseLabels(labelsStr string) map[string]string {
	labels := make(map[string]string)
	if labelsStr == "" {
		return labels
	}

	pairs := strings.Split(labelsStr, ",")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			labels[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return labels
}

// parseStringSlice parses a comma-separated string into a slice
func parseStringSlice(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

// loadConfigFile loads configuration from a YAML or JSON file
func loadConfigFile(configPath string) (*TemplateData, error) {
	if configPath == "" {
		return nil, nil
	}

	// Check if file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file '%s' does not exist", configPath)
	}

	// Read the file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	// Determine file type by extension
	ext := strings.ToLower(filepath.Ext(configPath))
	var config TemplateData

	switch ext {
	case ".yaml", ".yml":
		err = yaml.Unmarshal(data, &config)
	case ".json":
		err = json.Unmarshal(data, &config)
	default:
		return nil, fmt.Errorf("unsupported config file format: %s (supported: .yaml, .yml, .json)", ext)
	}

	if err != nil {
		return nil, fmt.Errorf("error parsing config file: %w", err)
	}

	return &config, nil
}

// mergeConfig merges config file values with flag values (flags take precedence)
func mergeConfig(configFile *TemplateData, flags *TemplateData) *TemplateData {
	if configFile == nil {
		return flags
	}

	result := *configFile

	// Merge flags (flags override config file values)
	if flags.ProjectName != "" {
		result.ProjectName = flags.ProjectName
	}
	if flags.ProjectID != "" {
		result.ProjectID = flags.ProjectID
	}
	if flags.Provider != "" && flags.Provider != "gcp" {
		result.Provider = flags.Provider
	}
	if flags.ModuleType != "" {
		result.ModuleType = flags.ModuleType
	}
	if flags.OutputDir != "" {
		result.OutputDir = flags.OutputDir
	}
	if flags.CustomTemplateDir != "" {
		result.CustomTemplateDir = flags.CustomTemplateDir
	}

	// Storage
	if flags.Storage {
		result.Storage = flags.Storage
	}
	if flags.StorageName != "" && flags.StorageName != "default-storage" {
		result.StorageName = flags.StorageName
	}
	if flags.StorageLocation != "" && flags.StorageLocation != "US" {
		result.StorageLocation = flags.StorageLocation
	}
	if flags.StorageVersioning {
		result.StorageVersioning = flags.StorageVersioning
	}

	// Network
	if flags.Network {
		result.Network = flags.Network
	}
	if flags.NetworkName != "" && flags.NetworkName != "default-network" {
		result.NetworkName = flags.NetworkName
	}
	if flags.Region != "" {
		result.Region = flags.Region
	}
	if flags.Zone != "" {
		result.Zone = flags.Zone
	}

	// Terraform config
	if flags.TerraformVersion != "" && flags.TerraformVersion != ">= 1.3" {
		result.TerraformVersion = flags.TerraformVersion
	}
	if flags.ProviderVersion != "" && flags.ProviderVersion != ">= 5.41, < 8" {
		result.ProviderVersion = flags.ProviderVersion
	}

	// Backend
	if flags.BackendType != "" && flags.BackendType != "gcs" {
		result.BackendType = flags.BackendType
	}
	if flags.BackendBucket != "" {
		result.BackendBucket = flags.BackendBucket
	}
	if flags.BackendPrefix != "" && flags.BackendPrefix != "terraform/state" {
		result.BackendPrefix = flags.BackendPrefix
	}
	if flags.BackendRegion != "" {
		result.BackendRegion = flags.BackendRegion
	}

	// Modules
	if flags.EnableCompute {
		result.EnableCompute = flags.EnableCompute
	}
	if flags.EnableDatabase {
		result.EnableDatabase = flags.EnableDatabase
	}
	if flags.EnableMonitoring {
		result.EnableMonitoring = flags.EnableMonitoring
	}
	if flags.EnableIAM {
		result.EnableIAM = flags.EnableIAM
	}
	if flags.EnableSecurity {
		result.EnableSecurity = flags.EnableSecurity
	}
	if flags.EnableGKE {
		result.EnableGKE = flags.EnableGKE
	}

	// Labels and tags (merge maps/slices)
	if len(flags.Labels) > 0 {
		if result.Labels == nil {
			result.Labels = make(map[string]string)
		}
		for k, v := range flags.Labels {
			result.Labels[k] = v
		}
	}
	if len(flags.Tags) > 0 {
		result.Tags = flags.Tags
	}

	// Additional variables
	if flags.BillingAccount != "" {
		result.BillingAccount = flags.BillingAccount
	}
	if flags.OrganizationID != "" {
		result.OrganizationID = flags.OrganizationID
	}
	if flags.FolderID != "" {
		result.FolderID = flags.FolderID
	}
	if len(flags.ActivateAPIs) > 0 {
		result.ActivateAPIs = flags.ActivateAPIs
	}

	return &result
}

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Bootstrapping core terraform files",
	Long: `Initialize the core terraform files required for any new terraform project.

This command supports two methods of configuration:
1. Using a configuration file (recommended for complex setups):
   tf-bootstrap init --config-file config.yaml

2. Using command-line flags:
   tf-bootstrap init --name my-project --provider gcp --enable-compute

Command-line flags override values from the configuration file.
See config.example.yaml or config.example.json for configuration file format.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Check for config file first
		configFile, _ := cmd.Flags().GetString("config-file")
		var configFileData *TemplateData
		var err error

		if configFile != "" {
			fmt.Printf("Loading configuration from: %s\n", configFile)
			configFileData, err = loadConfigFile(configFile)
			if err != nil {
				fmt.Printf("Error loading config file: %v\n", err)
				return
			}
		}

		// Get basic flags
		provider, _ := cmd.Flags().GetString("provider")
		moduleType, _ := cmd.Flags().GetString("type")
		projectName, _ := cmd.Flags().GetString("name")
		projectID, _ := cmd.Flags().GetString("project-id")
		outputDir, _ := cmd.Flags().GetString("output-dir")
		customTemplateDir, _ := cmd.Flags().GetString("template-dir")

		// Storage flags
		storage, _ := cmd.Flags().GetBool("storage")
		storageName, _ := cmd.Flags().GetString("storage-name")
		storageLocation, _ := cmd.Flags().GetString("storage-location")
		storageVersioning, _ := cmd.Flags().GetBool("storage-versioning")

		// Network flags
		network, _ := cmd.Flags().GetBool("network")
		networkName, _ := cmd.Flags().GetString("network-name")
		region, _ := cmd.Flags().GetString("region")
		zone, _ := cmd.Flags().GetString("zone")

		// Terraform configuration flags
		terraformVersion, _ := cmd.Flags().GetString("terraform-version")
		providerVersion, _ := cmd.Flags().GetString("provider-version")

		// Backend configuration flags
		backendType, _ := cmd.Flags().GetString("backend-type")
		backendBucket, _ := cmd.Flags().GetString("backend-bucket")
		backendPrefix, _ := cmd.Flags().GetString("backend-prefix")
		backendRegion, _ := cmd.Flags().GetString("backend-region")

		// Module enablement flags
		enableCompute, _ := cmd.Flags().GetBool("enable-compute")
		enableDatabase, _ := cmd.Flags().GetBool("enable-database")
		enableMonitoring, _ := cmd.Flags().GetBool("enable-monitoring")
		enableIAM, _ := cmd.Flags().GetBool("enable-iam")
		enableSecurity, _ := cmd.Flags().GetBool("enable-security")
		enableGKE, _ := cmd.Flags().GetBool("enable-gke")

		// Labels and tags
		labelsStr, _ := cmd.Flags().GetString("labels")
		tagsStr, _ := cmd.Flags().GetString("tags")

		// Additional variables
		billingAccount, _ := cmd.Flags().GetString("billing-account")
		organizationID, _ := cmd.Flags().GetString("organization-id")
		folderID, _ := cmd.Flags().GetString("folder-id")

		// API activation
		apisStr, _ := cmd.Flags().GetString("activate-apis")

		// Prepare flags data
		flagsData := TemplateData{
			ProjectName:       projectName,
			ProjectID:         projectID,
			Provider:          provider,
			ModuleType:        moduleType,
			Storage:           storage,
			StorageName:       storageName,
			StorageLocation:   storageLocation,
			StorageVersioning: storageVersioning,
			Network:           network,
			NetworkName:       networkName,
			Region:            region,
			Zone:              zone,
			TerraformVersion:  terraformVersion,
			ProviderVersion:   providerVersion,
			BackendType:       backendType,
			BackendBucket:     backendBucket,
			BackendPrefix:     backendPrefix,
			BackendRegion:     backendRegion,
			EnableCompute:     enableCompute,
			EnableDatabase:    enableDatabase,
			EnableMonitoring:  enableMonitoring,
			EnableIAM:         enableIAM,
			EnableSecurity:    enableSecurity,
			EnableGKE:         enableGKE,
			Labels:            parseLabels(labelsStr),
			Tags:              parseStringSlice(tagsStr),
			BillingAccount:    billingAccount,
			OrganizationID:    organizationID,
			FolderID:          folderID,
			ActivateAPIs:      parseStringSlice(apisStr),
			CustomTemplateDir: customTemplateDir,
			OutputDir:         outputDir,
		}

		// Merge config file with flags (flags take precedence)
		var data *TemplateData
		if configFileData != nil {
			data = mergeConfig(configFileData, &flagsData)
		} else {
			data = &flagsData
		}

		// Use project name as project ID if not specified
		if data.ProjectID == "" {
			data.ProjectID = data.ProjectName
		}

		// Use project name as output directory if not specified
		if data.OutputDir == "" {
			data.OutputDir = data.ProjectName
		}

		// Validate required fields
		if data.ProjectName == "" {
			if configFile != "" {
				fmt.Println("Error: Project name is required. Set 'projectName' in config file or use --name flag")
			} else {
				fmt.Println("Error: Project name is required. Use --name flag or --config-file")
			}
			return
		}

		// Determine template directory
		var templateDir string
		if data.CustomTemplateDir != "" {
			templateDir = data.CustomTemplateDir
		} else {
			templateDir = fmt.Sprintf("templates/%s", data.Provider)
			if data.ModuleType != "" {
				templateDir = fmt.Sprintf("templates/%s/%s", data.Provider, data.ModuleType)
			}
		}

		// Check if template directory exists
		if _, err := os.Stat(templateDir); os.IsNotExist(err) {
			fmt.Printf("Error: Template directory '%s' does not exist\n", templateDir)
			return
		}

		// Create the output directory
		err = os.MkdirAll(data.OutputDir, 0755)
		if err != nil {
			fmt.Printf("Error creating output directory '%s': %v\n", data.OutputDir, err)
			return
		}

		fmt.Printf("Initializing Terraform project '%s' in '%s'...\n", data.ProjectName, data.OutputDir)
		fmt.Printf("Using templates from: %s\n", templateDir)

		// Walk through the template directory
		err = filepath.Walk(templateDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			// Skip directories
			if info.IsDir() {
				return nil
			}

			// Create the destination file path
			relPath, err := filepath.Rel(templateDir, path)
			if err != nil {
				return err
			}

			destPath := filepath.Join(data.OutputDir, relPath)
			// Remove .tmpl extension if present
			destPath = strings.TrimSuffix(destPath, ".tmpl")

			// Create the destination directory
			err = os.MkdirAll(filepath.Dir(destPath), 0755)
			if err != nil {
				return err
			}

			// Read the template file
			templateContent, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			// Parse and execute the template with custom functions
			t := template.New("file").Funcs(template.FuncMap{
				"join":  strings.Join,
				"upper": strings.ToUpper,
				"lower": strings.ToLower,
			})
			t, err = t.Parse(string(templateContent))
			if err != nil {
				return fmt.Errorf("error parsing template %s: %w", path, err)
			}

			destFile, err := os.Create(destPath)
			if err != nil {
				return fmt.Errorf("error creating destination file %s: %w", destPath, err)
			}
			defer destFile.Close()

			err = t.Execute(destFile, data)
			if err != nil {
				return fmt.Errorf("error executing template %s: %w", path, err)
			}

			fmt.Printf("  Created: %s\n", destPath)
			return nil
		})

		if err != nil {
			fmt.Printf("Error processing templates: %v\n", err)
			return
		}

		fmt.Printf("\nSuccessfully initialized Terraform project '%s'!\n", data.ProjectName)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Config file flag (alternative to individual flags)
	initCmd.Flags().String("config-file", "", "Path to YAML or JSON configuration file (alternative to using individual flags)")

	// Basic flags
	initCmd.Flags().StringP("provider", "p", "gcp", "Cloud provider (e.g., gcp, aws, azure)")
	initCmd.Flags().StringP("type", "t", "", "Type of module to bootstrap (e.g., compute, gke, network)")
	initCmd.Flags().StringP("name", "n", "", "Name of the terraform module/project to be created")
	// Note: name is only required if config-file is not provided
	initCmd.Flags().String("project-id", "", "Project ID (defaults to project name if not specified)")
	initCmd.Flags().String("output-dir", "", "Output directory for generated files (defaults to project name)")
	initCmd.Flags().String("template-dir", "", "Custom template directory path (overrides default template location)")

	// Storage flags
	initCmd.Flags().Bool("storage", false, "Enable storage resource")
	initCmd.Flags().String("storage-name", "default-storage", "Name of the storage resource")
	initCmd.Flags().String("storage-location", "US", "Location for storage resource")
	initCmd.Flags().Bool("storage-versioning", false, "Enable versioning for storage resource")

	// Network flags
	initCmd.Flags().Bool("network", false, "Enable network resource")
	initCmd.Flags().String("network-name", "default-network", "Name of the network resource")
	initCmd.Flags().String("region", "", "Default region for resources")
	initCmd.Flags().String("zone", "", "Default zone for resources")

	// Terraform configuration flags
	initCmd.Flags().String("terraform-version", ">= 1.3", "Required Terraform version constraint")
	initCmd.Flags().String("provider-version", ">= 5.41, < 8", "Required provider version constraint")

	// Backend configuration flags
	initCmd.Flags().String("backend-type", "gcs", "Backend type (gcs, s3, azurerm, local)")
	initCmd.Flags().String("backend-bucket", "", "Backend bucket name for state storage")
	initCmd.Flags().String("backend-prefix", "terraform/state", "Backend prefix/path for state files")
	initCmd.Flags().String("backend-region", "", "Backend region (required for some backends)")

	// Module enablement flags
	initCmd.Flags().Bool("enable-compute", false, "Enable compute module resources")
	initCmd.Flags().Bool("enable-database", false, "Enable database module resources")
	initCmd.Flags().Bool("enable-monitoring", false, "Enable monitoring module resources")
	initCmd.Flags().Bool("enable-iam", false, "Enable IAM module resources")
	initCmd.Flags().Bool("enable-security", false, "Enable security module resources")
	initCmd.Flags().Bool("enable-gke", false, "Enable GKE/Kubernetes module resources")

	// Labels and tags
	initCmd.Flags().String("labels", "", "Comma-separated key=value pairs for labels (e.g., env=prod,team=platform)")
	initCmd.Flags().String("tags", "", "Comma-separated list of tags")

	// Additional variables
	initCmd.Flags().String("billing-account", "", "Billing account ID")
	initCmd.Flags().String("organization-id", "", "Organization ID")
	initCmd.Flags().String("folder-id", "", "Folder ID")

	// API activation
	initCmd.Flags().String("activate-apis", "", "Comma-separated list of APIs to activate (e.g., compute.googleapis.com,storage.googleapis.com)")
}

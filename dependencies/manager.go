package dependencies

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/utils"

	"github.com/samber/do/v2"
	ort "github.com/yalue/onnxruntime_go"
	"go.uber.org/zap"
	"gopkg.in/pipe.v2"
)

const (
	ONNXRuntimeVersion = "1.22.0" // Muss immer mit go.mod übereinstimmen
)

// Service interface defines dependency management functionality
type Service interface {
	EnsureDependencies() error
	ValidateDependencies() error
	InitializeONNXRuntime() error
	DestroyEnvironment()
}

// dependencies manages application dependencies
type dependencies struct {
	logger      *logging.Logger
	initialized bool
}

// NewService creates a new dependencies service following the DI pattern
func NewService(injector do.Injector) (Service, error) {
	logger := do.MustInvoke[*logging.Logger](injector)

	return &dependencies{
		logger:      logger,
		initialized: false,
	}, nil
}

// EnsureDependencies checks and installs required dependencies
func (d *dependencies) EnsureDependencies() error {
	d.logger.Info("Checking dependencies...")

	// Check if paplay is installed
	if err := d.checkAndInstallPaplay(); err != nil {
		return fmt.Errorf("failed to install paplay: %w", err)
	}

	// Check if ONNX Runtime is installed
	if err := d.checkAndInstallONNXRuntime(); err != nil {
		return fmt.Errorf("failed to install ONNX Runtime: %w", err)
	}

	d.logger.Info("All dependencies are installed and available")
	return nil
}

// checkAndInstallPaplay checks if paplay is available and installs it if needed
func (d *dependencies) checkAndInstallPaplay() error {
	d.logger.Info("Checking for paplay...")

	// Check if paplay is available
	if _, err := exec.LookPath("paplay"); err != nil {
		d.logger.Info("paplay not found, installing pulse-utils...")

		// Try to install using apt
		cmd := exec.Command("sudo", "apt", "install", "-y", "pulse-utils")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to install pulse-utils: %w", err)
		}

		d.logger.Info("pulse-utils installed successfully")
	} else {
		d.logger.Info("paplay is already installed")
	}

	return nil
}

// checkAndInstallONNXRuntime checks if ONNX Runtime is available and installs it if needed
func (d *dependencies) checkAndInstallONNXRuntime() error {
	d.logger.Info("Checking for ONNX Runtime...")

	// Check if ONNX Runtime library exists
	libPath, err := d.findONNXRuntime()
	if err != nil {
		d.logger.Info("ONNX Runtime not found, installing...")
		return d.installONNXRuntime()
	}

	d.logger.Info("ONNX Runtime found", zap.String("path", libPath))
	return nil
}

// findONNXRuntime finds the exact ONNX Runtime library path - ONLY accepts the required version
func (d *dependencies) findONNXRuntime() (string, error) {
	// Check if ONNXRUNTIME_LIB_PATH is set and validate it matches our version
	if envPath := os.Getenv("ONNXRUNTIME_LIB_PATH"); envPath != "" {
		if _, err := os.Stat(envPath); err == nil {
			// Verify the environment path contains the required version
			if !strings.Contains(envPath, ONNXRuntimeVersion) {
				d.logger.Warn("Environment ONNXRUNTIME_LIB_PATH points to wrong version",
					zap.String("path", envPath),
					zap.String("required_version", ONNXRuntimeVersion))
				return "", fmt.Errorf("ONNX Runtime v%s is required, but environment points to different version", ONNXRuntimeVersion)
			}
			d.logger.Debug("Using environment ONNXRUNTIME_LIB_PATH with correct version", zap.String("path", envPath))
			return envPath, nil
		}
	}

	// Search ONLY for the exact version library in common paths
	versionedLibName := fmt.Sprintf("libonnxruntime.so.%s", ONNXRuntimeVersion)
	paths := []string{
		filepath.Join("/usr/local/lib", versionedLibName),
		filepath.Join("/usr/lib", versionedLibName),
		filepath.Join("/usr/local/lib64", versionedLibName),
		filepath.Join("/usr/lib64", versionedLibName),
	}

	// First, try to find the exact versioned library
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			d.logger.Debug("Found exact version ONNX Runtime", zap.String("path", path))
			return path, nil
		}
	}

	// If exact version not found, check for any ONNX Runtime to provide helpful error message
	warningPaths := []string{
		"/usr/local/lib/libonnxruntime.so*",
		"/usr/lib/libonnxruntime.so*",
		"/usr/local/lib64/libonnxruntime.so*",
		"/usr/lib64/libonnxruntime.so*",
	}

	var foundVersions []string
	for _, pattern := range warningPaths {
		matches, err := filepath.Glob(pattern)
		if err == nil && len(matches) > 0 {
			foundVersions = append(foundVersions, matches...)
		}
	}

	if len(foundVersions) > 0 {
		d.logger.Warn("Found incompatible ONNX Runtime versions",
			zap.Strings("found", foundVersions),
			zap.String("required_version", ONNXRuntimeVersion))
		return "", fmt.Errorf("Found ONNX Runtime versions but none match required v%s. Found: %s. Please install v%s",
			ONNXRuntimeVersion, strings.Join(foundVersions, ", "), ONNXRuntimeVersion)
	}

	return "", fmt.Errorf("ONNX Runtime v%s library not found. Please run 'speech deps install' to install the correct version", ONNXRuntimeVersion)
}

// installONNXRuntime installs the ONNX Runtime library using curl piped directly to tar
func (d *dependencies) installONNXRuntime() error {
	d.logger.Info("Installing ONNX Runtime...")

	versionedUrl := fmt.Sprintf("https://github.com/microsoft/onnxruntime/releases/download/v%s/onnxruntime-linux-x64-%s.tgz", ONNXRuntimeVersion, ONNXRuntimeVersion)
	dirName := fmt.Sprintf("onnxruntime-linux-x64-%s", ONNXRuntimeVersion)

	// Use pipe.Line to stream curl directly to tar (no intermediate file)
	downloadExtract := pipe.Line(
		pipe.Exec("curl", "-L", versionedUrl),
		pipe.Exec("tar", "-xz"),
	)

	// Create installation script using pipe.Script for elegant sequential operations
	script := pipe.Script(
		// Download and extract in one pipeline
		downloadExtract,

		// Create directories if they don't exist
		pipe.Exec("sudo", "mkdir", "-p", "/usr/local/lib", "/usr/local/include"),

		// Copy libraries and include files
		pipe.Exec("sudo", "cp", "-r", fmt.Sprintf("%s/lib/*", dirName), "/usr/local/lib/"),
		pipe.Exec("sudo", "cp", "-r", fmt.Sprintf("%s/include/*", dirName), "/usr/local/include/"),

		// Update library cache
		pipe.Exec("sudo", "ldconfig"),

		// Clean up extracted directory
		pipe.Exec("rm", "-rf", dirName),
	)

	// Execute the script and handle output
	if err := utils.RunPipeVerbose(script); err != nil {
		return fmt.Errorf("failed to install ONNX Runtime: %w", err)
	}

	d.logger.Info("ONNX Runtime installed successfully")
	return nil
}

// ValidateDependencies validates that all required dependencies are available
func (d *dependencies) ValidateDependencies() error {
	d.logger.Debug("Validating dependencies...")

	// Check if paplay is available
	if _, err := exec.LookPath("paplay"); err != nil {
		return fmt.Errorf("paplay not found: %w", err)
	}

	// Check if ONNX Runtime is available
	_, err := d.findONNXRuntime()
	if err != nil {
		return fmt.Errorf("ONNX Runtime not found: %w", err)
	}

	d.logger.Debug("All dependencies are valid")
	return nil
}

// InitializeONNXRuntime initializes the ONNX Runtime environment
func (d *dependencies) InitializeONNXRuntime() error {
	if d.initialized {
		d.logger.Debug("ONNX Runtime already initialized")
		return nil
	}

	d.logger.Info("Initializing ONNX Runtime...")

	// Find the ONNX runtime library path
	libPath, err := d.findONNXRuntime()
	if err != nil {
		return fmt.Errorf("ONNX Runtime library not found: %w", err)
	}

	// Set the environment variable for ONNX runtime
	os.Setenv("ONNXRUNTIME_LIB_PATH", libPath)

	// Set the shared library path for the ONNX runtime package
	ort.SetSharedLibraryPath(libPath)

	// Initialize the ONNX Runtime environment
	if err := ort.InitializeEnvironment(); err != nil {
		return fmt.Errorf("failed to initialize ONNX Runtime environment: %w", err)
	}

	d.initialized = true
	d.logger.Info("ONNX Runtime initialized successfully", zap.String("library_path", libPath))
	return nil
}

// DestroyEnvironment cleans up the ONNX Runtime environment
func (d *dependencies) DestroyEnvironment() {
	if d.initialized {
		d.logger.Info("Destroying ONNX Runtime environment...")
		ort.DestroyEnvironment()
		d.initialized = false
	}
}

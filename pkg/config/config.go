package config

type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	Extractor ExtractorConfig
	Analyzer  AnalyzerConfig
	Domain    DomainConfig
	Logging   LoggingConfig
	Storage   StorageConfig
}

type AppConfig struct {
	Name        string
	Version    string
	Environment string
}

type DatabaseConfig struct {
	Type         string
	Path         string
	MaxOpenConns int
	MaxIdleConns int
}

type ExtractorConfig struct {
	Audio  AudioConfig
	Video  VideoConfig
	Text   TextConfig
	Image  ImageConfig
}

type AudioConfig struct {
	Enabled     bool
	ASRProvider string
	ModelPath   string
}

type VideoConfig struct {
	Enabled        bool
	FrameSampleRate int
	OCRProvider    string
}

type TextConfig struct {
	Enabled bool
}

type ImageConfig struct {
	Enabled     bool
	OCRProvider string
}

type AnalyzerConfig struct {
	Sentiment  SentimentConfig
	Topic      TopicConfig
	Prediction PredictionConfig
}

type SentimentConfig struct {
	Enabled  bool
	Provider string
}

type TopicConfig struct {
	Enabled             bool
	ConfidenceThreshold float64
}

type PredictionConfig struct {
	Enabled      bool
	TimeHorizons []string
}

type DomainConfig struct {
	Energy      DomainItemConfig
	Tech        DomainItemConfig
	Finance     DomainItemConfig
	RealEstate  DomainItemConfig
}

type DomainItemConfig struct {
	Enabled  bool
	Keywords []string
}

type LoggingConfig struct {
	Level  string
	Format string
	Output string
}

type StorageConfig struct {
	BatchSize      int
	FlushInterval  string
}

var AppConfig *Config

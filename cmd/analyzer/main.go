package main

import (
	"context"
	"flag"
	"financial-up-analyzer/internal/analyzer"
	"financial-up-analyzer/internal/domain"
	"financial-up-analyzer/internal/extractor"
	"financial-up-analyzer/internal/model"
	"financial-up-analyzer/internal/pipeline"
	"financial-up-analyzer/internal/processor"
	"financial-up-analyzer/internal/storage"
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "Path to config file")
	sourceType := flag.String("type", "text", "Source type: audio, video, text, image")
	inputPath := flag.String("input", "", "Input file path")
	flag.Parse()

	if *inputPath == "" {
		fmt.Println("Input path is required")
		os.Exit(1)
	}

	viper.SetConfigFile(*configPath)
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Warning: Failed to read config file: %v\n", err)
	}

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	appLog := zerolog.New(os.Stdout).With().Timestamp().Logger()

	ctx := context.Background()

	repo, err := storage.NewSQLiteRepository("./data/analyzer.db")
	if err != nil {
		appLog.Fatal().Err(err).Msg("Failed to create repository")
	}
	defer repo.Close()

	var sourceModelType model.SourceType
	switch *sourceType {
	case "audio":
		sourceModelType = model.SourceTypeAudio
	case "video":
		sourceModelType = model.SourceTypeVideo
	case "text":
		sourceModelType = model.SourceTypeText
	case "image":
		sourceModelType = model.SourceTypeImage
	default:
		appLog.Fatal().Str("type", *sourceType).Msg("Invalid source type")
	}

	audioExtractor := extractor.NewAudioExtractor("", true)
	videoExtractor := extractor.NewVideoExtractor(1, true)
	textExtractor := extractor.NewTextExtractor(true)
	imageExtractor := extractor.NewImageExtractor(true)

	extractorFactory := extractor.NewExtractorFactory(
		audioExtractor,
		videoExtractor,
		textExtractor,
		imageExtractor,
	)

	ext := extractorFactory.GetExtractor(sourceModelType)
	if ext == nil {
		appLog.Fatal().Str("type", *sourceType).Msg("No extractor available for this type")
	}

	appLog.Info().Str("file", *inputPath).Msg("Extracting content")
	rawContent, err := ext.Extract(*inputPath)
	if err != nil {
		appLog.Fatal().Err(err).Msg("Failed to extract content")
	}

	appLog.Info().Str("content_id", rawContent.ID).Msg("Content extracted")

	audioProcessor := processor.NewAudioProcessor(true)
	videoProcessor := processor.NewVideoProcessor(true)
	textProcessor := processor.NewTextProcessor(true)
	imageProcessor := processor.NewImageProcessor(true)

	sentimentAnalyzer := analyzer.NewSentimentAnalyzer()
	topicAnalyzer := analyzer.NewTopicAnalyzer()
	predictionAnalyzer := analyzer.NewPredictionAnalyzer()

	energyDomain := domain.NewEnergyDomain()
	techDomain := domain.NewTechDomain()
	financeDomain := domain.NewFinanceDomain()
	realEstateDomain := domain.NewRealEstateDomain()

	p := pipeline.NewPipeline(&pipeline.PipelineConfig{
		Processors: map[model.SourceType]pipeline.Processor{
			model.SourceTypeAudio: audioProcessor,
			model.SourceTypeVideo: videoProcessor,
			model.SourceTypeText:  textProcessor,
			model.SourceTypeImage: imageProcessor,
		},
		Analyzers: []analyzer.Analyzer{
			sentimentAnalyzer,
			topicAnalyzer,
			predictionAnalyzer,
		},
		Classifiers: []domain.DomainClassifier{
			energyDomain,
			techDomain,
			financeDomain,
			realEstateDomain,
		},
		Repository: repo,
	})

	appLog.Info().Msg("Processing content through pipeline")
	processedContent, predictions, err := p.Process(ctx, rawContent)
	if err != nil {
		appLog.Fatal().Err(err).Msg("Failed to process content")
	}

	appLog.Info().
		Str("content_id", processedContent.ID).
		Int("prediction_count", len(predictions)).
		Msg("Pipeline processing completed")

	fmt.Println("\n=== Content Summary ===")
	fmt.Printf("ID: %s\n", processedContent.ID)
	fmt.Printf("Type: %s\n", processedContent.SourceType)
	fmt.Printf("Text Length: %d\n", len(processedContent.RawText))
	fmt.Printf("Content: %s\n", processedContent.RawText)

	if len(predictions) > 0 {
		fmt.Println("\n=== Predictions ===")
		for i, pred := range predictions {
			fmt.Printf("%d. Domain: %s, Direction: %s, Confidence: %.2f\n",
				i+1, pred.Domain, pred.Direction, pred.Confidence)
			fmt.Printf("   Text: %s\n", pred.PredictionText)
		}
	}
}

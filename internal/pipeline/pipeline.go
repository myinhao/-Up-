package pipeline

import (
	"context"
	"errors"
	"financial-up-analyzer/internal/analyzer"
	"financial-up-analyzer/internal/domain"
	"financial-up-analyzer/internal/model"
	"financial-up-analyzer/internal/storage"
	"fmt"

	"github.com/rs/zerolog/log"
)

type Processor interface {
	Process(content *model.Content) (*model.Content, error)
}

type Pipeline struct {
	processors    map[model.SourceType]Processor
	analyzers     []analyzer.Analyzer
	classifiers   []domain.DomainClassifier
	repository    storage.Repository
}

type PipelineConfig struct {
	Processors  map[model.SourceType]Processor
	Analyzers  []analyzer.Analyzer
	Classifiers []domain.DomainClassifier
	Repository storage.Repository
}

func NewPipeline(config *PipelineConfig) *Pipeline {
	if config.Processors == nil {
		config.Processors = make(map[model.SourceType]Processor)
	}

	return &Pipeline{
		processors:  config.Processors,
		analyzers:   config.Analyzers,
		classifiers: config.Classifiers,
		repository:  config.Repository,
	}
}

func (p *Pipeline) Process(ctx context.Context, content *model.Content) (*model.Content, []*model.Prediction, error) {
	if content == nil {
		return nil, nil, errors.New("content is nil")
	}

	processedContent, err := p.processContent(ctx, content)
	if err != nil {
		log.Error().Err(err).Str("content_id", content.ID).Msg("Failed to process content")
		return nil, nil, err
	}

	analysisResult, err := p.analyzeContent(ctx, processedContent)
	if err != nil {
		log.Warn().Err(err).Str("content_id", content.ID).Msg("Analysis failed, continuing")
	}

	predictions, err := p.extractPredictions(ctx, processedContent, analysisResult)
	if err != nil {
		log.Warn().Err(err).Str("content_id", content.ID).Msg("Prediction extraction failed")
	}

	if err := p.saveContent(ctx, processedContent); err != nil {
		log.Error().Err(err).Str("content_id", content.ID).Msg("Failed to save content")
	}

	for _, pred := range predictions {
		if err := p.savePrediction(ctx, pred); err != nil {
			log.Error().Err(err).Str("prediction_id", pred.ID).Msg("Failed to save prediction")
		}
	}

	log.Info().
		Str("content_id", content.ID).
		Int("prediction_count", len(predictions)).
		Msg("Pipeline processing completed")

	return processedContent, predictions, nil
}

func (p *Pipeline) processContent(ctx context.Context, content *model.Content) (*model.Content, error) {
	processor, ok := p.processors[content.SourceType]
	if !ok {
		return content, nil
	}

	return processor.Process(content)
}

func (p *Pipeline) analyzeContent(ctx context.Context, content *model.Content) (*analyzer.AnalysisResult, error) {
	if len(p.analyzers) == 0 {
		return nil, nil
	}

	var result analyzer.AnalysisResult

	for _, a := range p.analyzers {
		analyzerResult, err := a.Analyze(ctx, content)
		if err != nil {
			log.Warn().Err(err).Str("analyzer", fmt.Sprintf("%T", a)).Msg("Analyzer failed")
			continue
		}

		if analyzerResult != nil {
			result.Sentiment = analyzerResult.Sentiment
			result.Topics = analyzerResult.Topics
			result.Entities = analyzerResult.Entities
		}
	}

	return &result, nil
}

func (p *Pipeline) extractPredictions(ctx context.Context, content *model.Content, analysis *analyzer.AnalysisResult) ([]*model.Prediction, error) {
	if len(p.classifiers) == 0 {
		return nil, nil
	}

	var predictions []*model.Prediction

	for _, classifier := range p.classifiers {
		if !classifier.IsPrediction(content.RawText) {
			continue
		}

		domains, confidence := classifier.Classify(content.RawText)
		if len(domains) == 0 {
			continue
		}

		prediction := model.NewPrediction(
			fmt.Sprintf("pred-%s-%d", content.ID, len(predictions)),
			content.Up主ID,
			content.ID,
			domains[0],
			content.RawText,
			"",
			model.DirectionNeutral,
			model.TimeHorizonMedium,
			confidence,
		)

		predictions = append(predictions, prediction)
	}

	return predictions, nil
}

func (p *Pipeline) saveContent(ctx context.Context, content *model.Content) error {
	if p.repository == nil {
		return nil
	}
	return p.repository.SaveContent(content)
}

func (p *Pipeline) savePrediction(ctx context.Context, prediction *model.Prediction) error {
	if p.repository == nil {
		return nil
	}
	return p.repository.SavePrediction(prediction)
}

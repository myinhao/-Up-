package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type HTMLGenerator struct {
	templatePath string
	outputPath  string
}

func NewHTMLGenerator(outputPath string) *HTMLGenerator {
	return &HTMLGenerator{
		outputPath: outputPath,
	}
}

type AnalysisResult struct {
	Platform   string
	ChannelID  string
	Videos     []VideoInfo
	Predictions []PredictionInfo
	GeneratedAt time.Time
}

type VideoInfo struct {
	ID          string
	Title       string
	URL         string
	Views       int64
	Likes       int64
	PublishedAt string
}

type PredictionInfo struct {
	Domain     string
	Text       string
	Direction  string
	Confidence float64
}

func (g *HTMLGenerator) Generate(results map[string]*AnalysisResult) error {
	html := g.buildHTML(results)

	dir := filepath.Dir(g.outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	if err := os.WriteFile(g.outputPath, []byte(html), 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	fmt.Printf("✅ HTML已更新: %s\n", g.outputPath)
	return nil
}

func (g *HTMLGenerator) buildHTML(results map[string]*AnalysisResult) string {
	var sb strings.Builder

	sb.WriteString(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>财经UP主分析 - 实时数据</title>
    <link href="https://fonts.googleapis.com/css2?family=Noto+Serif+SC:wght@400;600;700&family=Inter:wght@300;400;500;600&display=swap" rel="stylesheet">
    <style>
        :root {
            --primary: #2d3436;
            --accent: #e17055;
            --accent-light: #fab1a0;
            --background: #faf9f7;
            --surface: #ffffff;
            --text: #2d3436;
            --text-light: #636e72;
            --border: #dfe6e9;
            --energy: #00b894;
            --tech: #0984e3;
            --finance: #fdcb6e;
            --realestate: #6c5ce7;
        }
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: 'Inter', 'Noto Serif SC', sans-serif;
            background: var(--background);
            color: var(--text);
            line-height: 1.6;
        }
        .container { max-width: 1400px; margin: 0 auto; padding: 2rem; }
        header {
            background: linear-gradient(135deg, var(--primary) 0%, #636e72 100%);
            color: white;
            padding: 3rem 0;
            margin-bottom: 3rem;
        }
        header h1 { font-family: 'Noto Serif SC', serif; font-size: 2.5rem; font-weight: 700; margin-bottom: 0.5rem; }
        header .subtitle { opacity: 0.9; font-size: 1.1rem; }
        .timestamp { 
            background: var(--surface);
            padding: 1rem 1.5rem;
            border-radius: 8px;
            margin-top: 1.5rem;
            display: inline-block;
            color: var(--text-light);
            font-size: 0.9rem;
        }
        .stats-bar {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 1.5rem;
            margin-bottom: 3rem;
        }
        .stat-card {
            background: var(--surface);
            padding: 2rem;
            border-radius: 12px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
            text-align: center;
        }
        .stat-number { font-size: 3rem; font-weight: 700; color: var(--accent); font-family: 'Inter', sans-serif; }
        .stat-label { font-size: 1rem; color: var(--text-light); margin-top: 0.5rem; }
        .platform-section {
            background: var(--surface);
            border-radius: 16px;
            padding: 2.5rem;
            margin-bottom: 2rem;
            box-shadow: 0 2px 8px rgba(0,0,0,0.08);
        }
        .platform-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 2rem;
            padding-bottom: 1rem;
            border-bottom: 2px solid var(--border);
        }
        .platform-name {
            font-family: 'Noto Serif SC', serif;
            font-size: 1.75rem;
            font-weight: 600;
            display: flex;
            align-items: center;
            gap: 0.75rem;
        }
        .platform-badge {
            padding: 0.25rem 1rem;
            background: var(--accent);
            color: white;
            border-radius: 20px;
            font-size: 0.85rem;
        }
        .videos-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
            gap: 1.5rem;
        }
        .video-card {
            background: var(--background);
            border-radius: 12px;
            padding: 1.5rem;
            transition: all 0.3s ease;
            border: 2px solid transparent;
        }
        .video-card:hover {
            border-color: var(--accent);
            transform: translateY(-4px);
            box-shadow: 0 8px 24px rgba(0,0,0,0.1);
        }
        .video-title {
            font-weight: 600;
            font-size: 1.1rem;
            margin-bottom: 0.75rem;
            line-height: 1.4;
        }
        .video-meta {
            display: flex;
            gap: 1rem;
            font-size: 0.9rem;
            color: var(--text-light);
            margin-bottom: 1rem;
        }
        .video-link {
            display: inline-block;
            padding: 0.5rem 1rem;
            background: var(--primary);
            color: white;
            border-radius: 6px;
            text-decoration: none;
            font-size: 0.9rem;
            transition: background 0.3s ease;
        }
        .video-link:hover { background: var(--accent); }
        .predictions-section {
            margin-top: 2rem;
            padding-top: 2rem;
            border-top: 2px solid var(--border);
        }
        .predictions-title {
            font-family: 'Noto Serif SC', serif;
            font-size: 1.25rem;
            font-weight: 600;
            margin-bottom: 1.5rem;
        }
        .prediction-item {
            background: var(--background);
            padding: 1.25rem;
            border-radius: 10px;
            margin-bottom: 1rem;
            border-left: 4px solid var(--accent);
        }
        .prediction-domain {
            display: inline-block;
            padding: 0.25rem 1rem;
            border-radius: 20px;
            font-size: 0.85rem;
            font-weight: 500;
            margin-bottom: 0.5rem;
        }
        .prediction-domain.能源 { background: var(--energy); color: white; }
        .prediction-domain.科技 { background: var(--tech); color: white; }
        .prediction-domain.金融 { background: var(--finance); color: #2d3436; }
        .prediction-domain.房地产 { background: var(--realestate); color: white; }
        .prediction-text { font-size: 1rem; line-height: 1.8; margin: 0.5rem 0; }
        .prediction-direction {
            display: inline-flex;
            align-items: center;
            gap: 0.25rem;
            padding: 0.25rem 0.75rem;
            border-radius: 20px;
            font-size: 0.85rem;
            font-weight: 500;
        }
        .prediction-direction.多 { background: var(--energy); color: white; }
        .prediction-direction.空 { background: #d63031; color: white; }
        .prediction-direction.中性 { background: #636e72; color: white; }
        footer {
            text-align: center;
            padding: 3rem 0;
            color: var(--text-light);
            font-size: 0.9rem;
        }
        @keyframes fadeIn {
            from { opacity: 0; transform: translateY(20px); }
            to { opacity: 1; transform: translateY(0); }
        }
        .fade-in { animation: fadeIn 0.6s ease forwards; }
    </style>
</head>
<body>
    <header>
        <div class="container">
            <h1>📊 财经UP主分析系统</h1>
            <p class="subtitle">实时追踪财经UP主预测，分析市场趋势</p>
            <div class="timestamp">
                <span>🕒 最后更新: `)
	sb.WriteString(time.Now().Format("2006-01-02 15:04:05"))
	sb.WriteString(`</span>
            </div>
        </div>
    </header>

    <main class="container">
        <div class="stats-bar">
            <div class="stat-card">
                <div class="stat-number">`)
	
	totalVideos := 0
	for _, result := range results {
		totalVideos += len(result.Videos)
	}
	sb.WriteString(fmt.Sprintf("%d", totalVideos))
	sb.WriteString(`</div>
                <div class="stat-label">总视频数</div>
            </div>
            <div class="stat-card">
                <div class="stat-number">`)
	
	totalPredictions := 0
	for _, result := range results {
		totalPredictions += len(result.Predictions)
	}
	sb.WriteString(fmt.Sprintf("%d", totalPredictions))
	sb.WriteString(`</div>
                <div class="stat-label">分析预测</div>
            </div>
            <div class="stat-card">
                <div class="stat-number">`)
	
	sb.WriteString(fmt.Sprintf("%d", len(results)))
	sb.WriteString(`</div>
                <div class="stat-label">监测平台</div>
            </div>
            <div class="stat-card">
                <div class="stat-number">`)
	
	positiveCount := 0
	for _, result := range results {
		for _, pred := range result.Predictions {
			if pred.Direction == "多" {
				positiveCount++
			}
		}
	}
	sb.WriteString(fmt.Sprintf("%d", positiveCount))
	sb.WriteString(`</div>
                <div class="stat-label">看多预测</div>
            </div>
        </div>
`)

	for platform, result := range results {
		sb.WriteString(fmt.Sprintf(`
        <section class="platform-section fade-in">
            <div class="platform-header">
                <div class="platform-name">
                    🏛️ %s
                    <span class="platform-badge">%s</span>
                </div>
            </div>

            <div class="videos-grid">
`, result.ChannelID, platform))

		for _, video := range result.Videos {
			sb.WriteString(fmt.Sprintf(`
                <div class="video-card">
                    <div class="video-title">%s</div>
                    <div class="video-meta">
                        <span>👁️ %d</span>
                        <span>❤️ %d</span>
                        <span>📅 %s</span>
                    </div>
                    <a href="%s" class="video-link" target="_blank">查看视频</a>
                </div>
`, video.Title, video.Views, video.Likes, video.PublishedAt, video.URL))
		}

		if len(result.Predictions) > 0 {
			sb.WriteString(`
            </div>

            <div class="predictions-section">
                <h3 class="predictions-title">📈 预测分析</h3>
`)
			for _, pred := range result.Predictions {
				sb.WriteString(fmt.Sprintf(`
                <div class="prediction-item">
                    <span class="prediction-domain %s">%s</span>
                    <p class="prediction-text">%s</p>
                    <span class="prediction-direction %s">%s</span>
                    <span style="margin-left: 1rem; color: var(--text-light);">置信度: %.0f%%</span>
                </div>
`, pred.Domain, pred.Domain, pred.Text, pred.Direction, pred.Direction, pred.Confidence*100))
			}
		}

		sb.WriteString(`
            </div>
        </section>
`)
	}

	sb.WriteString(`
    </main>

    <footer>
        <div class="container">
            <p>财经UP主分析系统 | 全自动数据采集与分析</p>
        </div>
    </footer>
</body>
</html>
`)

	return sb.String()
}

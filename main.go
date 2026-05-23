package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math"
	"math/rand"
	"net/http"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Word struct {
	Word   string `json:"word"`
	Level  int    `json:"level"`
	Index  int    `json:"index"`
}

type TestSession struct {
	ID                string
	CurrentLevel      int
	ConsecutiveCorrect int
	ConsecutiveWrong  int
	AskedWords        map[int]map[int]bool
	Answers           []Answer
	StartTime         time.Time
	CurrentWord       *Word
}

type Answer struct {
	Word      string `json:"word"`
	Level     int    `json:"level"`
	Known     bool   `json:"known"`
	Timestamp int64  `json:"timestamp"`
}

type TestResult struct {
	ID          int64   `json:"id"`
	VocabSize   int     `json:"vocab_size"`
	TotalWords  int     `json:"total_words"`
	CorrectRate float64 `json:"correct_rate"`
	CreatedAt   int64   `json:"created_at"`
	LevelStats  string  `json:"level_stats"`
}

type LevelWordCount struct {
	Level            int
	Name             string
	LevelWords       int
	CumulativeWords  int
}

var levelInfo = []LevelWordCount{
	{Level: 1, Name: "A1", LevelWords: 500, CumulativeWords: 500},
	{Level: 2, Name: "A2", LevelWords: 1000, CumulativeWords: 1500},
	{Level: 3, Name: "B1", LevelWords: 2000, CumulativeWords: 3500},
	{Level: 4, Name: "B2", LevelWords: 3000, CumulativeWords: 6500},
	{Level: 5, Name: "C1", LevelWords: 4000, CumulativeWords: 10500},
	{Level: 6, Name: "C2", LevelWords: 5000, CumulativeWords: 15500},
}

var vocabulary = [][]string{
	{
		"the", "be", "to", "of", "and", "a", "in", "that", "have", "i",
		"it", "for", "not", "on", "with", "he", "as", "you", "do", "at",
		"this", "but", "his", "by", "from", "they", "we", "say", "her", "she",
		"or", "an", "will", "my", "one", "all", "would", "there", "their", "what",
		"so", "up", "out", "if", "about", "who", "get", "which", "go", "me",
		"when", "make", "can", "like", "time", "no", "just", "him", "know", "take",
		"people", "into", "year", "your", "good", "some", "could", "them", "see", "other",
		"than", "then", "now", "look", "only", "come", "its", "over", "think", "also",
		"back", "after", "use", "two", "how", "our", "work", "first", "well", "way",
		"even", "new", "want", "because", "any", "these", "give", "day", "most", "us",
		"is", "are", "was", "were", "been", "being", "has", "had", "does", "did",
		"very", "just", "still", "should", "call", "ask", "need", "feel", "try", "leave",
	},
	{
		"able", "about", "above", "accept", "according", "account", "across", "action", "activity", "actually",
		"address", "admit", "adult", "affect", "after", "afternoon", "again", "against", "age", "agency",
		"agent", "ago", "agree", "agreement", "ahead", "air", "all", "allow", "almost", "alone",
		"along", "already", "also", "although", "always", "among", "amount", "analysis", "animal", "another",
		"answer", "anyone", "anything", "appear", "apply", "approach", "area", "argue", "arm", "around",
		"arrive", "art", "article", "artist", "assume", "attack", "attention", "audience", "author", "authority",
		"available", "avoid", "baby", "back", "bad", "bag", "ball", "bank", "bar", "base",
		"beautiful", "because", "become", "bed", "before", "begin", "behavior", "behind", "believe", "benefit",
		"best", "better", "between", "beyond", "big", "bill", "billion", "bit", "black", "blood",
		"board", "body", "book", "born", "both", "break", "bring", "brother", "budget", "build",
		"building", "business", "call", "camera", "campaign", "cancer", "candidate", "car", "card", "care",
		"career", "carry", "case", "catch", "cause", "cell", "center", "central", "century", "certain",
	},
	{
		"absolutely", "academic", "accept", "access", "accident", "accomplish", "according", "account", "achieve", "acquire",
		"across", "action", "active", "activity", "actual", "actually", "adapt", "add", "addition", "address",
		"adequate", "adjust", "administration", "admire", "admission", "adult", "advance", "advantage", "adventure", "advertise",
		"advice", "advise", "affair", "affect", "afford", "afraid", "afterwards", "again", "against", "age",
		"agency", "agenda", "agent", "aggressive", "ago", "agree", "agreement", "ahead", "aim", "aircraft",
		"alarm", "album", "alcohol", "alive", "allow", "almost", "alone", "along", "alongside", "already",
		"also", "alternative", "although", "altogether", "always", "amazing", "ambition", "america", "amount", "analysis",
		"ancient", "anger", "angle", "angry", "animal", "announce", "annoy", "another", "answer", "anxious",
		"anybody", "anymore", "anyone", "anything", "anyway", "anywhere", "apart", "apartment", "apparent", "apparently",
		"appeal", "appear", "appearance", "apple", "application", "apply", "appoint", "appreciate", "approach", "appropriate",
		"approve", "approximately", "architect", "area", "argue", "argument", "arise", "army", "around", "arrange",
		"arrest", "arrival", "article", "artificial", "artist", "aspect", "assault", "assembly", "assert", "assess",
	},
	{
		"abandon", "ability", "absence", "absolute", "absorb", "abstract", "absurd", "abundance", "accelerate", "accept",
		"accessible", "acclaim", "accommodate", "accompany", "accomplish", "accord", "accordingly", "accumulate", "accuracy", "accurate",
		"accuse", "achieve", "acknowledge", "acquire", "acquisition", "across", "activate", "acute", "adapt", "adequate",
		"adjacent", "adjust", "administer", "admire", "admission", "admit", "adolescent", "adopt", "advance", "advantage",
		"adventure", "advocate", "aesthetic", "affect", "affirm", "afford", "aggregate", "allege", "alleviate", "allocate",
		"allow", "alongside", "alter", "alternative", "altogether", "amateur", "ambassador", "ambiguous", "ambitious", "amend",
		"analogous", "analyze", "anecdote", "announce", "annual", "anticipate", "anxiety", "apparent", "appeal", "appreciate",
		"approach", "appropriate", "approve", "aptitude", "arbitrary", "arch", "architect", "arise", "arouse", "arrange",
		"articulate", "assemble", "assert", "assess", "assign", "assimilate", "assist", "associate", "assume", "assure",
		"astonish", "attach", "attain", "attempt", "attend", "attitude", "attract", "attribute", "authentic", "author",
		"authority", "authorize", "automatic", "autonomous", "available", "average", "aversion", "avoid", "await", "aware",
		"awesome", "awkward", "bachelor", "backward", "ban", "bankrupt", "barely", "barrier", "battery", "behalf",
	},
	{
		"abbreviate", "aberration", "abhor", "abide", "abnormal", "abolish", "abominable", "aboriginal", "abortive", "abound",
		"abreast", "abrupt", "abscond", "absentee", "absolute", "absolve", "absorb", "abstain", "abstract", "absurd",
		"abundant", "abuse", "accede", "accelerate", "accept", "access", "accidental", "acclaim", "acclimate", "acclivity",
		"accolade", "accommodate", "accomplice", "accord", "accost", "accrue", "accumulate", "accuracy", "accuse", "acerbate",
		"achievement", "acknowledge", "acme", "acquiesce", "acquire", "acquit", "acrimonious", "acumen", "adamant", "adapt",
		"addendum", "adept", "adhere", "adjacent", "adjourn", "adjunct", "administer", "admonish", "adolescent", "adopt",
		"adorable", "adroit", "adulterate", "advent", "adversary", "adverse", "advocate", "aesthetic", "affable", "affect",
		"affinity", "affirm", "affluence", "affront", "agenda", "aggrandize", "aggregate", "aggressive", "aghast", "agile",
		"agitate", "agnostic", "agog", "agonize", "agrarian", "alacrity", "albeit", "alchemy", "alert", "alias",
		"alienate", "allegory", "allocate", "allude", "allure", "ally", "altruistic", "amalgamate", "ambiguous", "ambivalent",
		"ameliorate", "amenable", "amend", "amiable", "amicable", "amnesia", "amnesty", "amoral", "amorphous", "amortize",
		"analogous", "anachronism", "anarchy", "anathema", "ancestor", "anecdote", "anemic", "angst", "animosity", "annihilate",
	},
	{
		"abate", "abbreviate", "abdicate", "aberration", "abhor", "abide", "abject", "abjure", "abnegate", "abnormal",
		"abolish", "abominable", "aboriginal", "abortive", "abound", "abreast", "abrogate", "abrupt", "abscond", "absentee",
		"absolute", "absolve", "absorb", "abstain", "abstract", "absurd", "abundant", "abuse", "abysmal", "accede",
		"accelerate", "accept", "access", "accidental", "acclaim", "acclimate", "acclivity", "accolade", "accommodate", "accomplice",
		"accord", "accost", "accrue", "accumulate", "accuracy", "accuse", "acerbate", "achievement", "acknowledge", "acme",
		"acquiesce", "acquire", "acquit", "acrimonious", "acumen", "adamant", "adapt", "addendum", "adept", "adhere",
		"adjacent", "adjourn", "adjunct", "administer", "admonish", "adolescent", "adopt", "adorable", "adroit", "adulterate",
		"advent", "adversary", "adverse", "advocate", "aesthetic", "affable", "affect", "affinity", "affirm", "affluence",
		"affront", "agenda", "aggrandize", "aggregate", "aggressive", "aghast", "agile", "agitate", "agnostic", "agog",
		"agonize", "agrarian", "alacrity", "albeit", "alchemy", "alert", "alias", "alienate", "allegory", "allocate",
		"allude", "allure", "ally", "altruistic", "amalgamate", "ambiguous", "ambivalent", "ameliorate", "amenable", "amend",
		"amiable", "amicable", "amnesia", "amnesty", "amoral", "amorphous", "amortize", "analogous", "anachronism", "anarchy",
		"anathema", "ancestor", "anecdote", "anemic", "angst", "animosity", "annihilate", "anomaly", "antagonist", "antedate",
		"anterior", "anthem", "anthology", "anthropomorphic", "anticipate", "antithesis", "apathetic", "apex", "aphorism", "apiary",
		"aplomb", "apocryphal", "apogee", "apostasy", "apparition", "appease", "appellation", "append", "appertain", "apposite",
		"apprehension", "approbation", "appropriate", "apropos", "aptitude", "arbitrary", "arboreal", "arcane", "archaic", "ardent",
		"arduous", "argot", "arid", "aristocracy", "arrhythmic", "arrogant", "articulate", "artifice", "artless", "ascendancy",
		"ascetic", "aseptic", "ashen", "asinine", "askance", "askew", "asperity", "aspersion", "assail", "assent",
		"assertion", "assess", "assiduous", "assimilate", "associate", "assuage", "astringent", "astute", "asylum", "atavistic",
	},
}

var (
	db           *sql.DB
	sessions     = make(map[string]*TestSession)
	sessionsMu   sync.Mutex
	randSource   = rand.New(rand.NewSource(time.Now().UnixNano()))
)

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./vocabtest.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS test_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			vocab_size INTEGER NOT NULL,
			total_words INTEGER NOT NULL,
			correct_rate REAL NOT NULL,
			created_at INTEGER NOT NULL,
			level_stats TEXT
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/start", handleStart)
	http.HandleFunc("/api/next", handleNext)
	http.HandleFunc("/api/answer", handleAnswer)
	http.HandleFunc("/api/finish", handleFinish)
	http.HandleFunc("/api/history", handleHistory)

	fmt.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>词汇量测试</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            max-width: 700px;
            width: 100%;
            padding: 40px;
        }
        h1 {
            color: #333;
            text-align: center;
            margin-bottom: 10px;
            font-size: 28px;
        }
        .subtitle {
            text-align: center;
            color: #666;
            margin-bottom: 30px;
        }
        .screen { display: none; }
        .screen.active { display: block; }
        .btn {
            padding: 14px 32px;
            border: none;
            border-radius: 10px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s;
            margin: 5px;
        }
        .btn-primary {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        .btn-primary:hover { transform: translateY(-2px); box-shadow: 0 5px 20px rgba(102,126,234,0.4); }
        .btn-success {
            background: linear-gradient(135deg, #11998e 0%, #38ef7d 100%);
            color: white;
        }
        .btn-success:hover { transform: translateY(-2px); box-shadow: 0 5px 20px rgba(17,153,142,0.4); }
        .btn-danger {
            background: linear-gradient(135deg, #eb3349 0%, #f45c43 100%);
            color: white;
        }
        .btn-danger:hover { transform: translateY(-2px); box-shadow: 0 5px 20px rgba(235,51,73,0.4); }
        .btn-secondary {
            background: #f0f0f0;
            color: #333;
        }
        .btn-secondary:hover { background: #e0e0e0; }
        .word-display {
            text-align: center;
            padding: 60px 20px;
            background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
            border-radius: 15px;
            margin: 30px 0;
        }
        .word {
            font-size: 48px;
            font-weight: 700;
            color: #333;
            margin-bottom: 10px;
            word-break: break-all;
        }
        .level-badge {
            display: inline-block;
            padding: 4px 12px;
            background: #667eea;
            color: white;
            border-radius: 20px;
            font-size: 12px;
            font-weight: 600;
        }
        .progress {
            background: #e0e0e0;
            height: 8px;
            border-radius: 4px;
            overflow: hidden;
            margin-bottom: 20px;
        }
        .progress-bar {
            height: 100%;
            background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
            transition: width 0.3s;
        }
        .button-group {
            display: flex;
            gap: 15px;
            justify-content: center;
            flex-wrap: wrap;
        }
        .result-card {
            text-align: center;
            padding: 40px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            border-radius: 15px;
            color: white;
            margin: 20px 0;
        }
        .result-number {
            font-size: 64px;
            font-weight: 700;
            margin: 10px 0;
        }
        .result-label {
            font-size: 18px;
            opacity: 0.9;
        }
        .result-details {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
            gap: 15px;
            margin: 20px 0;
        }
        .detail-item {
            background: #f5f7fa;
            padding: 15px;
            border-radius: 10px;
            text-align: center;
        }
        .detail-value {
            font-size: 24px;
            font-weight: 700;
            color: #667eea;
        }
        .detail-label {
            font-size: 12px;
            color: #666;
            margin-top: 4px;
        }
        .history-section {
            margin-top: 30px;
        }
        .history-title {
            font-size: 20px;
            color: #333;
            margin-bottom: 15px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .chart-container {
            background: #f5f7fa;
            border-radius: 10px;
            padding: 20px;
            margin-bottom: 20px;
        }
        canvas {
            width: 100%;
            height: 200px;
        }
        .history-list {
            max-height: 300px;
            overflow-y: auto;
        }
        .history-item {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 15px;
            background: #f5f7fa;
            border-radius: 10px;
            margin-bottom: 10px;
        }
        .history-date {
            color: #666;
            font-size: 14px;
        }
        .history-vocab {
            font-size: 20px;
            font-weight: 700;
            color: #667eea;
        }
        .level-breakdown {
            display: grid;
            grid-template-columns: repeat(6, 1fr);
            gap: 8px;
            margin-top: 15px;
        }
        .level-bar {
            text-align: center;
        }
        .level-bar-fill {
            height: 60px;
            background: #e0e0e0;
            border-radius: 5px;
            position: relative;
            overflow: hidden;
        }
        .level-bar-fill > div {
            position: absolute;
            bottom: 0;
            left: 0;
            right: 0;
            background: linear-gradient(180deg, #667eea 0%, #764ba2 100%);
            transition: height 0.5s;
        }
        .level-bar-label {
            font-size: 11px;
            font-weight: 600;
            color: #666;
            margin-top: 4px;
        }
        .start-info {
            background: #f5f7fa;
            padding: 20px;
            border-radius: 10px;
            margin: 20px 0;
            line-height: 1.8;
            color: #555;
        }
        .start-info ul {
            margin-left: 20px;
            margin-top: 10px;
        }
        .center { text-align: center; }
        .empty {
            text-align: center;
            color: #999;
            padding: 40px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>📚 英语词汇量测试</h1>
        <p class="subtitle">基于自适应算法，准确评估你的词汇量</p>

        <div id="start-screen" class="screen active">
            <div class="start-info">
                <p><strong>测试说明：</strong></p>
                <ul>
                    <li>测试包含约 25 个单词，预计 3-5 分钟</li>
                    <li>系统会根据你的回答动态调整难度</li>
                    <li>覆盖 A1 到 C2 六个级别</li>
                    <li>请诚实选择「认识」或「不认识」</li>
                </ul>
            </div>
            <div class="center">
                <button class="btn btn-primary" onclick="startTest()">开始测试</button>
                <button class="btn btn-secondary" onclick="showHistory()">查看历史记录</button>
            </div>
        </div>

        <div id="test-screen" class="screen">
            <div class="progress">
                <div class="progress-bar" id="progress-bar" style="width: 0%"></div>
            </div>
            <p style="text-align: center; color: #666; margin-bottom: 10px;">
                第 <span id="question-num">1</span> / <span id="total-questions">25</span> 题
            </p>
            <div class="word-display">
                <span class="level-badge" id="level-badge">A1</span>
                <div class="word" id="current-word">loading...</div>
            </div>
            <div class="button-group">
                <button class="btn btn-success" onclick="answer(true)">✓ 认识</button>
                <button class="btn btn-danger" onclick="answer(false)">✗ 不认识</button>
            </div>
        </div>

        <div id="result-screen" class="screen">
            <div class="result-card">
                <div class="result-label">你的词汇量大约是</div>
                <div class="result-number" id="result-vocab">0</div>
                <div class="result-label">个单词</div>
            </div>
            <div class="result-details">
                <div class="detail-item">
                    <div class="detail-value" id="result-total">0</div>
                    <div class="detail-label">答题数</div>
                </div>
                <div class="detail-item">
                    <div class="detail-value" id="result-rate">0%</div>
                    <div class="detail-label">认识率</div>
                </div>
                <div class="detail-item">
                    <div class="detail-value" id="result-level">--</div>
                    <div class="detail-label">对应级别</div>
                </div>
            </div>
            <div class="level-breakdown" id="level-breakdown"></div>
            <div class="button-group" style="margin-top: 30px;">
                <button class="btn btn-primary" onclick="startTest()">再测一次</button>
                <button class="btn btn-secondary" onclick="showHistory()">查看历史</button>
                <button class="btn btn-secondary" onclick="showStart()">返回首页</button>
            </div>
        </div>

        <div id="history-screen" class="screen">
            <div class="history-title">
                <span>📊 历史测试记录</span>
                <button class="btn btn-secondary" onclick="showStart()" style="padding: 8px 16px; font-size: 14px;">返回</button>
            </div>
            <div class="chart-container">
                <canvas id="trend-chart"></canvas>
            </div>
            <div class="history-list" id="history-list"></div>
        </div>
    </div>

    <script>
        let sessionId = null;
        let questionsAnswered = 0;
        let totalQuestions = 25;
        let currentWord = null;

        function showScreen(id) {
            document.querySelectorAll('.screen').forEach(s => s.classList.remove('active'));
            document.getElementById(id).classList.add('active');
        }

        function showStart() {
            showScreen('start-screen');
        }

        async function startTest() {
            try {
                const res = await fetch('/api/start', { method: 'POST' });
                const data = await res.json();
                sessionId = data.session_id;
                questionsAnswered = 0;
                totalQuestions = data.total_questions || 25;
                document.getElementById('total-questions').textContent = totalQuestions;
                showScreen('test-screen');
                updateWordDisplay(data);
            } catch (e) {
                alert('启动测试失败: ' + e.message);
            }
        }

        function updateWordDisplay(data) {
            currentWord = { word: data.word, level: data.level };
            document.getElementById('current-word').textContent = data.word;
            document.getElementById('level-badge').textContent = getLevelName(data.level);
            document.getElementById('question-num').textContent = data.question_num || (questionsAnswered + 1);
            const progress = (questionsAnswered / totalQuestions) * 100;
            document.getElementById('progress-bar').style.width = progress + '%';
        }

        async function answer(known) {
            if (!currentWord) return;
            try {
                const res = await fetch('/api/answer', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        session_id: sessionId,
                        answer: known ? 'know' : 'unknown'
                    })
                });
                const data = await res.json();
                questionsAnswered++;
                if (data.finished || questionsAnswered >= totalQuestions) {
                    await finishTest();
                } else {
                    updateWordDisplay(data);
                }
            } catch (e) {
                alert('提交答案失败: ' + e.message);
            }
        }

        async function finishTest() {
            try {
                const res = await fetch('/api/finish?session_id=' + encodeURIComponent(sessionId));
                const data = await res.json();
                document.getElementById('result-vocab').textContent = data.vocab_size.toLocaleString();
                document.getElementById('result-total').textContent = data.total_words;
                document.getElementById('result-rate').textContent = Math.round(data.correct_rate * 100) + '%';
                document.getElementById('result-level').textContent = data.level || '--';
                renderLevelBreakdown(data.level_breakdown || {});
                showScreen('result-screen');
            } catch (e) {
                alert('计算结果失败: ' + e.message);
            }
        }

        function renderLevelBreakdown(breakdown) {
            const container = document.getElementById('level-breakdown');
            container.innerHTML = '';
            const levels = ['A1', 'A2', 'B1', 'B2', 'C1', 'C2'];
            levels.forEach(function(lvl, i) {
                const d = breakdown[lvl] || { known: 0, total: 0 };
                const pct = d.total > 0 ? (d.known / d.total) * 100 : 0;
                const div = document.createElement('div');
                div.className = 'level-bar';
                div.innerHTML = '<div class="level-bar-fill"><div style="height: ' + pct + '%"></div></div>' +
                    '<div class="level-bar-label">' + lvl + '<br>' + d.known + '/' + d.total + '</div>';
                container.appendChild(div);
            });
        }

        async function showHistory() {
            try {
                const res = await fetch('/api/history');
                const data = await res.json();
                renderTrendChart(data);
                renderHistoryList(data);
                showScreen('history-screen');
            } catch (e) {
                alert('加载历史失败: ' + e.message);
            }
        }

        function renderTrendChart(records) {
            const canvas = document.getElementById('trend-chart');
            const ctx = canvas.getContext('2d');
            const dpr = window.devicePixelRatio || 1;
            const rect = canvas.getBoundingClientRect();
            canvas.width = rect.width * dpr;
            canvas.height = rect.height * dpr;
            ctx.scale(dpr, dpr);

            const width = rect.width;
            const height = rect.height;
            const padding = { top: 20, right: 20, bottom: 30, left: 50 };

            ctx.clearRect(0, 0, width, height);

            if (!records || records.length === 0) {
                ctx.fillStyle = '#999';
                ctx.font = '14px sans-serif';
                ctx.textAlign = 'center';
                ctx.fillText('暂无历史记录', width / 2, height / 2);
                return;
            }

            const data = records.slice().reverse();
            const maxVocab = Math.max(...data.map(r => r.vocab_size)) * 1.1 || 1000;
            const minVocab = 0;

            ctx.strokeStyle = '#e0e0e0';
            ctx.lineWidth = 1;
            for (let i = 0; i <= 4; i++) {
                const y = padding.top + (height - padding.top - padding.bottom) * (i / 4);
                ctx.beginPath();
                ctx.moveTo(padding.left, y);
                ctx.lineTo(width - padding.right, y);
                ctx.stroke();
                const val = Math.round(maxVocab * (1 - i / 4));
                ctx.fillStyle = '#999';
                ctx.font = '11px sans-serif';
                ctx.textAlign = 'right';
                ctx.fillText(val.toLocaleString(), padding.left - 5, y + 4);
            }

            if (data.length > 1) {
                const gradient = ctx.createLinearGradient(0, padding.top, 0, height - padding.bottom);
                gradient.addColorStop(0, 'rgba(102, 126, 234, 0.3)');
                gradient.addColorStop(1, 'rgba(102, 126, 234, 0)');

                ctx.beginPath();
                ctx.moveTo(padding.left, height - padding.bottom);
                data.forEach((r, i) => {
                    const x = padding.left + (width - padding.left - padding.right) * (i / (data.length - 1));
                    const y = padding.top + (height - padding.top - padding.bottom) * (1 - (r.vocab_size - minVocab) / (maxVocab - minVocab));
                    ctx.lineTo(x, y);
                });
                ctx.lineTo(width - padding.right, height - padding.bottom);
                ctx.closePath();
                ctx.fillStyle = gradient;
                ctx.fill();

                ctx.beginPath();
                ctx.strokeStyle = '#667eea';
                ctx.lineWidth = 2.5;
                data.forEach((r, i) => {
                    const x = padding.left + (width - padding.left - padding.right) * (i / (data.length - 1));
                    const y = padding.top + (height - padding.top - padding.bottom) * (1 - (r.vocab_size - minVocab) / (maxVocab - minVocab));
                    if (i === 0) ctx.moveTo(x, y);
                    else ctx.lineTo(x, y);
                });
                ctx.stroke();

                data.forEach((r, i) => {
                    const x = padding.left + (width - padding.left - padding.right) * (i / (data.length - 1));
                    const y = padding.top + (height - padding.top - padding.bottom) * (1 - (r.vocab_size - minVocab) / (maxVocab - minVocab));
                    ctx.beginPath();
                    ctx.arc(x, y, 4, 0, Math.PI * 2);
                    ctx.fillStyle = '#fff';
                    ctx.fill();
                    ctx.strokeStyle = '#667eea';
                    ctx.lineWidth = 2;
                    ctx.stroke();

                    const date = new Date(r.created_at * 1000);
                    ctx.fillStyle = '#666';
                    ctx.font = '10px sans-serif';
                    ctx.textAlign = 'center';
                    ctx.fillText((date.getMonth() + 1) + '/' + date.getDate(), x, height - padding.bottom + 15);
                });
            } else if (data.length === 1) {
                const x = width / 2;
                const y = padding.top + (height - padding.top - padding.bottom) * 0.5;
                ctx.beginPath();
                ctx.arc(x, y, 5, 0, Math.PI * 2);
                ctx.fillStyle = '#667eea';
                ctx.fill();
                ctx.fillStyle = '#667eea';
                ctx.font = 'bold 14px sans-serif';
                ctx.textAlign = 'center';
                ctx.fillText(data[0].vocab_size.toLocaleString(), x, y - 15);
            }

            ctx.fillStyle = '#666';
            ctx.font = '12px sans-serif';
            ctx.textAlign = 'center';
            ctx.fillText('词汇量变化趋势', width / 2, 14);
        }

        function renderHistoryList(records) {
            const container = document.getElementById('history-list');
            if (!records || records.length === 0) {
                container.innerHTML = '<div class="empty">暂无历史记录</div>';
                return;
            }
            container.innerHTML = records.map(function(r) {
                const date = new Date(r.created_at * 1000);
                const dateStr = date.toLocaleDateString('zh-CN') + ' ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' });
                return '<div class="history-item">' +
                    '<div>' +
                    '<div class="history-date">' + dateStr + '</div>' +
                    '<div style="color: #999; font-size: 12px; margin-top: 4px;">' +
                    r.total_words + ' 题 · 正确率 ' + Math.round(r.correct_rate * 100) + '%' +
                    '</div>' +
                    '</div>' +
                    '<div class="history-vocab">' + r.vocab_size.toLocaleString() + ' <span style="font-size: 14px; color: #999;">词</span></div>' +
                    '</div>';
            }).join('');
        }

        function getLevelName(level) {
            const names = ['', 'A1', 'A2', 'B1', 'B2', 'C1', 'C2'];
            return names[level] || '--';
        }
    </script>
</body>
</html>`
	tmpl, err := template.New("index").Parse(html)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, nil)
}

func handleStart(w http.ResponseWriter, r *http.Request) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()

	sessionID := fmt.Sprintf("%d", randSource.Int63())
	session := &TestSession{
		ID:                sessionID,
		CurrentLevel:      3,
		ConsecutiveCorrect: 0,
		ConsecutiveWrong:  0,
		AskedWords:        make(map[int]map[int]bool),
		Answers:           make([]Answer, 0, 30),
		StartTime:         time.Now(),
		CurrentWord:       nil,
	}
	for i := 1; i <= 6; i++ {
		session.AskedWords[i] = make(map[int]bool)
	}

	firstWord := selectNextWord(session)
	session.CurrentWord = firstWord
	sessions[sessionID] = session

	json.NewEncoder(w).Encode(map[string]interface{}{
		"session_id":      sessionID,
		"total_questions": 25,
		"word":            firstWord.Word,
		"level":           firstWord.Level,
		"question_num":    1,
	})
}

func handleNext(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	sessionsMu.Lock()
	session, exists := sessions[sessionID]
	sessionsMu.Unlock()

	if !exists {
		http.Error(w, "invalid session", 400)
		return
	}

	word := selectNextWord(session)
	if word == nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"finished": true})
		return
	}

	json.NewEncoder(w).Encode(word)
}

func selectNextWord(session *TestSession) *Word {
	level := session.CurrentLevel
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}

	words := vocabulary[level-1]
	maxAttempts := len(words) * 2

	for attempt := 0; attempt < maxAttempts; attempt++ {
		idx := randSource.Intn(len(words))
		if !session.AskedWords[level][idx] {
			session.AskedWords[level][idx] = true
			return &Word{
				Word:  words[idx],
				Level: level,
				Index: idx,
			}
		}
	}

	for l := 1; l <= 6; l++ {
		words = vocabulary[l-1]
		for i := 0; i < len(words); i++ {
			if !session.AskedWords[l][i] {
				session.AskedWords[l][i] = true
				return &Word{
					Word:  words[i],
					Level: l,
					Index: i,
				}
			}
		}
	}

	return nil
}

func handleAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID string `json:"session_id"`
		Answer    string `json:"answer"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	known := req.Answer == "know"

	sessionsMu.Lock()
	session, exists := sessions[req.SessionID]
	if !exists {
		sessionsMu.Unlock()
		http.Error(w, "invalid session", 400)
		return
	}

	if session.CurrentWord == nil {
		sessionsMu.Unlock()
		http.Error(w, "no current word", 400)
		return
	}

	answer := Answer{
		Word:      session.CurrentWord.Word,
		Level:     session.CurrentWord.Level,
		Known:     known,
		Timestamp: time.Now().Unix(),
	}
	session.Answers = append(session.Answers, answer)

	if known {
		session.ConsecutiveCorrect++
		session.ConsecutiveWrong = 0
		if session.ConsecutiveCorrect >= 2 {
			session.CurrentLevel = int(math.Min(6, float64(session.CurrentLevel+1)))
			session.ConsecutiveCorrect = 0
		}
	} else {
		session.ConsecutiveWrong++
		session.ConsecutiveCorrect = 0
		if session.ConsecutiveWrong >= 2 {
			session.CurrentLevel = int(math.Max(1, float64(session.CurrentLevel-1)))
			session.ConsecutiveWrong = 0
		}
	}

	finished := len(session.Answers) >= 25
	var nextWord *Word
	if !finished {
		nextWord = selectNextWord(session)
		session.CurrentWord = nextWord
	}
	sessionsMu.Unlock()

	response := map[string]interface{}{
		"finished":     finished,
		"question_num": len(session.Answers) + 1,
	}
	if !finished && nextWord != nil {
		response["word"] = nextWord.Word
		response["level"] = nextWord.Level
	}

	json.NewEncoder(w).Encode(response)
}

func handleFinish(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	sessionsMu.Lock()
	session, exists := sessions[sessionID]
	if exists {
		delete(sessions, sessionID)
	}
	sessionsMu.Unlock()

	if !exists {
		http.Error(w, "invalid session", 400)
		return
	}

	result := calculateVocabSize(session.Answers)

	levelStats, _ := json.Marshal(result.LevelBreakdown)

	res, err := db.Exec(`
		INSERT INTO test_results (vocab_size, total_words, correct_rate, created_at, level_stats)
		VALUES (?, ?, ?, ?, ?)
	`, result.VocabSize, result.TotalWords, result.CorrectRate, result.CreatedAt, string(levelStats))
	if err != nil {
		log.Printf("Failed to save result: %v", err)
	}

	result.ID, _ = res.LastInsertId()

	json.NewEncoder(w).Encode(result)
}

type VocabResult struct {
	ID            int64            `json:"id"`
	VocabSize     int              `json:"vocab_size"`
	TotalWords    int              `json:"total_words"`
	CorrectRate   float64          `json:"correct_rate"`
	CreatedAt     int64            `json:"created_at"`
	Level         string           `json:"level"`
	LevelBreakdown map[string]LevelStat `json:"level_breakdown"`
}

type LevelStat struct {
	Known int `json:"known"`
	Total int `json:"total"`
}

func calculateVocabSize(answers []Answer) *VocabResult {
	total := len(answers)
	known := 0
	levelStats := make(map[int]LevelStat)
	levelRates := make(map[int]float64)

	for _, a := range answers {
		if _, ok := levelStats[a.Level]; !ok {
			levelStats[a.Level] = LevelStat{}
		}
		ls := levelStats[a.Level]
		ls.Total++
		if a.Known {
			ls.Known++
			known++
		}
		levelStats[a.Level] = ls
	}

	for lvl, ls := range levelStats {
		if ls.Total > 0 {
			levelRates[lvl] = float64(ls.Known) / float64(ls.Total)
		} else {
			levelRates[lvl] = 0
		}
	}

	correctRate := 0.0
	if total > 0 {
		correctRate = float64(known) / float64(total)
	}

	passedLevel := 0
	for lvl := 1; lvl <= 6; lvl++ {
		if ls, ok := levelStats[lvl]; ok && ls.Total >= 2 {
			if levelRates[lvl] >= 0.7 {
				passedLevel = lvl
			}
		}
	}

	vocabSize := 0
	if passedLevel >= 6 {
		vocabSize = levelInfo[5].CumulativeWords
	} else if passedLevel >= 1 {
		baseVocab := levelInfo[passedLevel-1].CumulativeWords
		nextLevel := passedLevel + 1
		interpolated := 0
		if ls, ok := levelStats[nextLevel]; ok && ls.Total > 0 {
			interpolated = int(float64(levelInfo[nextLevel-1].LevelWords) * levelRates[nextLevel])
		}
		vocabSize = baseVocab + interpolated
	} else {
		if ls, ok := levelStats[1]; ok && ls.Total > 0 {
			vocabSize = int(float64(levelInfo[0].LevelWords) * levelRates[1])
		}
		if vocabSize < 100 {
			vocabSize = 100
		}
	}

	level := "--"
	if vocabSize >= levelInfo[5].CumulativeWords {
		level = "C2"
	} else if vocabSize >= levelInfo[4].CumulativeWords {
		level = "C1"
	} else if vocabSize >= levelInfo[3].CumulativeWords {
		level = "B2"
	} else if vocabSize >= levelInfo[2].CumulativeWords {
		level = "B1"
	} else if vocabSize >= levelInfo[1].CumulativeWords {
		level = "A2"
	} else {
		level = "A1"
	}

	levelBreakdown := make(map[string]LevelStat)
	levelNames := []string{"A1", "A2", "B1", "B2", "C1", "C2"}
	for i := 1; i <= 6; i++ {
		levelBreakdown[levelNames[i-1]] = levelStats[i]
	}

	return &VocabResult{
		VocabSize:      vocabSize,
		TotalWords:     total,
		CorrectRate:    correctRate,
		CreatedAt:      time.Now().Unix(),
		Level:          level,
		LevelBreakdown: levelBreakdown,
	}
}

func handleHistory(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT id, vocab_size, total_words, correct_rate, created_at, level_stats
		FROM test_results
		ORDER BY created_at DESC
		LIMIT 50
	`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	results := make([]TestResult, 0)
	for rows.Next() {
		var tr TestResult
		var levelStats sql.NullString
		err := rows.Scan(&tr.ID, &tr.VocabSize, &tr.TotalWords, &tr.CorrectRate, &tr.CreatedAt, &levelStats)
		if err != nil {
			log.Printf("Scan error: %v", err)
			continue
		}
		if levelStats.Valid {
			tr.LevelStats = levelStats.String
		}
		results = append(results, tr)
	}

	json.NewEncoder(w).Encode(results)
}

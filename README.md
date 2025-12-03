# Jin-Ji-Bao-Xi-SLOT

A high-payout slot machine with multiple free-spin modes and fixed jackpots — inspired by Light & Wonder's Jin Ji Bao Xi

[![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A comprehensive game fast test system for simulating, testing, and analyzing various scenarios of the "Golden Tree Fortune" game. The system includes game logic simulation, data statistics, script recording, and visualization playback capabilities.

## 📋 Table of Contents

- [Features](#-features)
- [Project Structure](#-project-structure)
- [Quick Start](#-quick-start)
- [Main Features](#-main-features)
- [Usage Guide](#-usage-guide)
- [Configuration Options](#%EF%B8%8F-configuration-options)
- [Output Files](#-output-files)
- [Technical Architecture](#%EF%B8%8F-technical-architecture)
- [Related Documentation](#-related-documentation)

## ✨ Features

### 🎮 Game Simulation
- **Main Game Simulation**: Complete reel game logic
- **Free Game (FG) Support**:
  - Normal FG (3×5 single board)
  - Golden FG (6×5 single board)
  - Normal TopUp (3×5 single board)
  - Golden TopUp (3×5 dual board)
- **Jackpot System**: Support for multiple Jackpot levels
- **Guarantee Mechanism**: Configurable guarantee spin functionality

### 📊 Data Statistics
- **RTP Calculation**: Automatic calculation of various RTP indicators
- **Multiple Distribution Statistics**: Detailed multiple range analysis
- **FG Statistics**: Statistics by type and strength group
- **Reel Set Analysis**: Detailed data for each reel set
- **Percentile Statistics**: Multi-dimensional data analysis

### 🎬 Script Recording & Playback
- **Automatic Script Recording**: Automatically records game process during fast testing
- **Multiple Classification Methods**: Save by multiple range or game type
- **Visualization Player**: HTML player with animation playback support
- **Filtering Function**: Filter by type or multiple range

### 📈 Data Export
- **CSV Export**: Reel Set data, Award Range data
- **JSON Scripts**: Structured game process records
- **Statistical Reports**: Detailed test result statistics

## 📁 Project Structure

```
Golden Tree Fortune/
├── main.go                    # Main program entry
├── go.mod                     # Go module definition
│
├── game/                      # Game logic
│   └── game_process.go        # Game processing core
│
├── odds/                      # Probability settings
│   ├── odds.go                # Probability configuration
│   └── odds_itemcard.go       # Item card probability
│
├── recorder/                  # Recorder module
│   ├── recorder.go            # Main data recorder
│   ├── script_recorder.go     # Script recorder
│   └── recorder_script_helper.go
│
├── play_data/                 # Game data structures
│   └── play_data.go
│
├── check/                     # Check logic
│   └── check.go
│
├── check_line/                # Line check
│   └── check_line.go
│
├── check_ways/                # Ways check
│   └── check_ways.go
│
├── chance/                    # Probability processing
│   └── chance.go
│
├── jackpot/                   # Jackpot system
│   └── jackpot.go
│
├── line_data/                 # Line data
│   └── line_data.go
│
├── tool_function/             # Utility functions
│   └── tool_function.go
│
├── Script/                    # Script output directory
│   ├── script_all_*.json      # Complete scripts
│   ├── multiple/               # Classified by multiple
│   └── fg/                     # Classified by FG type
│
├── 金樹報喜腳本播放器.html    # Script player
├── 金樹報喜完整版DEMO.html    # Full version DEMO
│
└── docs/
    ├── 如何產出腳本JSON.md
    ├── 腳本播放器使用說明.md
    └── 腳本記錄配置指南.md
```

## 🚀 Quick Start

### Prerequisites

- Go 1.20 or higher
- Modern browser (for script player)

### Installation & Running

1. **Clone the project**
```bash
git clone https://github.com/stone8000/Jin-Ji-Bao-Xi-SLOT.git
cd Jin-Ji-Bao-Xi-SLOT
```

2. **Install dependencies**
```bash
go mod download
```

3. **Run fast test**
```bash
go run main.go
```

After the fast test completes, the system will automatically:
- Output statistical results to terminal
- Generate CSV data files (`ReelSetData.csv`, `AwardRangeData.csv`)
- Save JSON script files to `Script/` directory

4. **View scripts**
Open `金樹報喜腳本播放器.html` in a browser and upload the generated JSON file to play.

## 🎯 Main Features

### 1. Game Simulation

The system supports complete game flow simulation:

- **Main Game**: Standard reel game with Wild, Scatter, and other special symbols
- **Free Game**: Four different types of FG modes
- **TopUp**: Special cumulative reward mechanism
- **Jackpot**: Multi-level Jackpot system

### 2. Data Statistics

Automatically calculates and outputs:

- Total bet, total win, RTP
- RTP and statistics for each Reel Set
- FG trigger rate, average multiple
- Multiple distribution (classified by range)
- Percentile data

### 3. Script Recording

Automatically records during fast testing:

- Board data (5 reels × 3 rows)
- Winning line information
- FG detailed process
- Multiple and statistical data

Recorded scripts can be saved by classification:
- By multiple range (x_eq_0, x_0_1, x_1_3, ...)
- By game type (main, normal_fg, golden_fg, ...)

### 4. Visualization Playback

Using the HTML player, you can:

- Animate game process playback
- View detailed information for each spin
- Filter games by specific type or multiple range
- View overall statistical data

## 📖 Usage Guide

### Basic Fast Test

Simply run the main program to start fast testing:

```bash
go run main.go
```

By default, it will execute a large number of test rounds (adjustable in `main.go` via `PRINT_INTERVAL` and `round`).

### Configure Script Recording

You can configure script recording in `main.go`:

```go
const SCRIPT_RECORD_LIMIT = 100000  // Record last N spins

func main() {
    // ...
    dataRecorder.SetScriptRecorderMaxRecords(SCRIPT_RECORD_LIMIT)
    // ...
}
```

### Disable Script Recording

If you don't need to generate JSON scripts:

```go
dataRecorder.DisableScriptRecorder()
```

### Adjust Test Rounds

Modify in `main.go`:

```go
round := PRINT_INTERVAL * 1000  // Adjust multiplier
```

## ⚙️ Configuration Options

### Main Configuration (main.go)

```go
const (
    PRINT_INTERVAL      = 1000000    // Output statistics every N rounds
    ODDS_VERSION        = "1.0.0"    // Probability version
    SCRIPT_RECORD_LIMIT = 100000     // Script record count
)
```

### Probability Settings (odds/odds.go)

You can adjust various probability parameters in `odds.go`:
- Reel set configuration
- FG trigger probability
- Jackpot probability
- Guarantee settings

### Auto In/Out Settings

```go
autoIn := probSetting.Bet_Cost * probSetting.Line_bet * 20
autoOut := probSetting.Bet_Cost * probSetting.Line_bet * 60
```

## 📤 Output Files

### CSV Files

- **ReelSetData.csv**: RTP and statistical data for each Reel Set
- **AwardRangeData.csv**: Award range data

### JSON Script Files

Saved in `Script/` directory:

```
Script/
├── script_all_YYYYMMDD_HHMMSS.json          # Complete script
├── multiple/                                 # Classified by multiple
│   ├── script_multiple_*_x_eq_0.json
│   ├── script_multiple_*_x_0_1.json
│   └── ...
└── fg/                                       # Classified by FG type
    ├── script_type_*_main.json
    ├── script_type_*_normal_fg.json
    └── ...
```

### Terminal Output

During fast testing, statistical information is periodically output, including:
- Total rounds, total bet, total win
- RTP percentage
- FG trigger count
- Maximum multiple
- RTP for each Reel Set

## 🏗️ Technical Architecture

### Core Modules

- **game_process**: Game logic core, handles all game flows
- **odds**: Probability settings and configuration management
- **recorder**: Data recording and statistics
- **jackpot**: Jackpot system management

### Game Flow

1. **Initialization**: Load probability settings, initialize recorder
2. **Game Loop**:
   - Deduct bet
   - Execute game logic (main game or FG)
   - Record results
   - Update statistics
3. **Output Results**: Statistical data, CSV, JSON scripts

### Data Structures

- **PlayInfo**: Player information and bet settings
- **MainResult**: Main game result
- **SpinRecord**: Single game record
- **FGDetail**: FG detailed information

## 📚 Related Documentation

The project includes detailed usage documentation:

- **[如何產出腳本JSON.md](如何產出腳本JSON.md)** - Detailed script recording instructions
- **[腳本播放器使用說明.md](腳本播放器使用說明.md)** - Player usage guide
- **[腳本記錄配置指南.md](腳本記錄配置指南.md)** - Configuration options guide

## 🎮 Game Type Descriptions

### Main Game
Standard reel game with 5 reels × 3 rows board.

### Normal FG
3×5 single board Free Game, performs multiple rounds of free games after trigger.

### Golden FG
6×5 single board Free Game, larger board provides more winning opportunities.

### Normal TopUp
3×5 single board TopUp mode, special cumulative reward mechanism.

### Golden TopUp
3×5 dual board TopUp mode, plays two boards simultaneously.

## 💡 Usage Recommendations

### Test Scale Recommendations

| Test Rounds | Recommended Records | Estimated File Size |
|------------|---------------------|---------------------|
| 100K rounds | 200-300 spins | 200-500 KB |
| 500K rounds | 500-800 spins | 500KB-1MB |
| 1M rounds | 1000-1500 spins | 1-2 MB |
| 10M rounds | 2000-3000 spins | 2-3 MB |

### Script File Selection

- **Want to see complete process**: Use `script_all_*.json`
- **Want to see high multiple games**: Use `multiple/script_multiple_*_x_100_200.json` etc.
- **Want to see specific FG**: Use `fg/script_type_*_normal_fg.json` etc.

## 🔧 Development Notes

### Extending Functionality

To add new features, main modification points:

1. **Game Logic**: `game/game_process.go`
2. **Probability Settings**: `odds/odds.go`
3. **Recorder**: `recorder/recorder.go`, `recorder/script_recorder.go`
4. **Statistics Calculation**: `recorder/recorder.go`

### Code Style

- Use Go standard code style
- Use meaningful names for functions and variables
- Add comments for important logic

## 📝 Notes

1. **File Size**: Individual JSON script files should not exceed 10MB
2. **Record Count**: Too many records will affect fast test speed, adjust according to test scale
3. **Path Issues**: Path display may have encoding issues on Windows systems, does not affect functionality
4. **Browser Compatibility**: Player recommends using latest versions of Chrome, Firefox, or Edge

## 📄 License

This project is licensed under the MIT License.

## 🤝 Contributing

Issues and Pull Requests are welcome!

---

**Jin-Ji-Bao-Xi-SLOT** - A high-payout slot machine with multiple free-spin modes and fixed jackpots 🎉

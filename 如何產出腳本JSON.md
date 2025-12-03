# 如何在快測時產出腳本JSON檔案

## 🎯 快速開始

### 1. 直接運行快測

```bash
go run main.go
```

快測完成後，會自動產出以下檔案：

```
專案根目錄/
├── Script/
│   ├── script_all_20251119_143022.json          # 完整腳本（所有記錄）
│   │
│   ├── multiple/                                 # 按倍數分類
│   │   ├── script_multiple_20251119_143022_x_eq_0.json
│   │   ├── script_multiple_20251119_143022_x_0_1.json
│   │   ├── script_multiple_20251119_143022_x_100_200.json
│   │   ├── script_multiple_20251119_143022_x_1000_2000.json
│   │   └── ... (其他倍數範圍)
│   │
│   └── fg/                                       # 按FG類型分類
│       ├── script_type_20251119_143022_main.json
│       ├── script_type_20251119_143022_normal_fg.json
│       ├── script_type_20251119_143022_golden_fg.json
│       ├── script_type_20251119_143022_normal_topup.json
│       └── script_type_20251119_143022_golden_topup.json
```

### 2. 查看腳本

用瀏覽器打開 **`金樹報喜腳本播放器.html`**，然後上傳產出的JSON檔案即可播放。

---

## ⚙️ 進階配置

### 調整記錄數量

預設記錄 **500手**。如果想要更改，有兩種方式：

#### 方法1：在 `recorder.go` 中修改預設值

```go
// 在 NewDataRecorder 函數中（第325行左右）
ScriptRecorder: NewScriptRecorder(500, "金樹報喜", odds_version),
//                                 ^^^
//                                 改成你想要的數量，例如 1000
```

#### 方法2：在 `main.go` 中動態設定

在 `main()` 函數中，`dataRecorder` 初始化後添加：

```go
func main() {
    // ... 原有代碼 ...
    
    dataRecorder = recorder.NewDataRecorder(playInfo, PRINT_INTERVAL, ODDS_VERSION)
    
    // 設定腳本記錄數量為 1000 手
    dataRecorder.SetScriptRecorderMaxRecords(1000)
    
    // ... 原有代碼 ...
}
```

### 禁用腳本記錄（不產出JSON）

如果不想產出JSON檔案，在 `main.go` 中添加：

```go
func main() {
    // ... 原有代碼 ...
    
    dataRecorder = recorder.NewDataRecorder(playInfo, PRINT_INTERVAL, ODDS_VERSION)
    
    // 禁用腳本記錄器
    dataRecorder.DisableScriptRecorder()
    
    // ... 原有代碼 ...
}
```

---

## 📊 記錄內容

每一手記錄包含：

- **spin_id**: 手數編號
- **type**: 遊戲類型（main / normal_fg / golden_fg / normal_topup / golden_topup）
- **bet**: 押注金額
- **win**: 贏分
- **win_multiple**: 倍數
- **reels**: 盤面資料（5輪 × 3行）
- **is_trigger_fg**: 是否觸發FG
- **fg_type**: FG類型（如果有觸發）

---

## 🎯 建議的記錄數量

根據測試規模選擇：

| 測試局數 | 建議記錄數 | 檔案大小估算 |
|---------|-----------|-------------|
| 10萬局 | 200-300手 | 200-500 KB |
| 50萬局 | 500-800手 | 500KB-1MB |
| 100萬局 | 1000-1500手 | 1-2 MB |
| 1000萬局 | 2000-3000手 | 2-3 MB |

**注意**：記錄太多手會讓檔案變大，播放器載入會變慢。建議單個檔案不要超過 10MB。

---

## 📝 輸出說明

快測結束後，會顯示類似以下訊息：

```
===== 保存腳本檔案 =====
腳本已保存到: Script/script_all_20251119_143022.json
記錄總手數: 500
總押注: 50000, 總贏分: 47500, RTP: 95.00%
✓ 完整腳本已保存: Script/script_all_20251119_143022.json
✓ 倍數分類腳本已保存到: Script/multiple/
✓ 類型分類腳本已保存到: Script/fg/

========== 腳本記錄統計 ==========
記錄總手數: 500
總押注: 50000
總贏分: 47500
RTP: 95.00%
最高倍數: 150.50x
FG觸發次數: 15
===================================
腳本檔案已保存完成！
請使用「金樹報喜腳本播放器.html」查看腳本
```

---

## 🔍 如何選擇要看哪個檔案

### 想看完整的遊戲過程
→ 使用 `Script/script_all_YYYYMMDD_HHMMSS.json`

### 想只看高倍的遊戲
→ 使用 `Script/multiple/script_multiple_YYYYMMDD_HHMMSS_x_100_200.json`  
→ 或更高倍的檔案

### 想只看FG遊戲
→ 使用 `Script/fg/script_type_YYYYMMDD_HHMMSS_normal_fg.json`  
→ 或其他FG類型的檔案

### 想看一般主遊戲
→ 使用 `Script/fg/script_type_YYYYMMDD_HHMMSS_main.json`

---

## ⚠️ 注意事項

1. **目錄會自動創建**  
   第一次運行時，`Script/`、`Script/multiple/`、`Script/fg/` 會自動創建

2. **只記錄前N手**  
   腳本記錄器只會記錄前N手（預設500手），超過後就不再記錄，不影響快測繼續進行

3. **不影響快測效能**  
   記錄腳本的開銷很小，對快測速度幾乎沒有影響

4. **檔案會累積**  
   每次快測都會產生新檔案（用時間戳區分），記得定期清理舊檔案

5. **Windows路徑問題**  
   如果看到路徑中有亂碼，這是正常的（Windows的編碼問題），不影響檔案產出

---

## 🎮 查看腳本的步驟

1. 運行快測：`go run main.go`
2. 等待快測完成（會看到 "腳本檔案已保存完成！"）
3. 用瀏覽器打開 `金樹報喜腳本播放器.html`
4. 點擊「選擇腳本檔案」按鈕
5. 選擇 `Script/` 目錄下的任一JSON檔案
6. 開始播放！

---

## 🛠️ 疑難排解

### Q: 沒有產出JSON檔案？
**A**: 檢查以下幾點：
1. 確認快測有執行完成
2. 檢查 `Script/` 目錄是否存在
3. 確認沒有調用 `DisableScriptRecorder()`

### Q: 檔案太小，只有幾KB？
**A**: 可能是記錄數量太少，或快測的局數小於記錄數量。增加測試局數或減少記錄數量。

### Q: 播放器無法載入JSON？
**A**: 檢查JSON檔案格式是否正確。可以用文字編輯器打開看看，確認是有效的JSON格式。

### Q: 想記錄所有的手，不限數量？
**A**: 不建議這樣做，因為檔案會非常大。如果真的需要，可以設定一個很大的數字：
```go
dataRecorder.SetScriptRecorderMaxRecords(99999999)
```

---

## 📚 相關文件

- **`腳本記錄配置指南.md`** - 詳細的配置說明和倍數分類
- **`腳本播放器使用說明.md`** - 播放器的詳細使用方法
- **`script_example.json`** - JSON格式範例

---

## 💡 小技巧

### 技巧1：快速找到高倍遊戲
直接打開 `Script/multiple/script_multiple_*_x_1000_2000.json` 等高倍檔案

### 技巧2：只記錄FG
```go
// 在記錄前檢查是否為FG
if isTriggerFG {
    dataRecorder.RecordMainGameToScript(...)
}
```

### 技巧3：按條件記錄
```go
// 只記錄10倍以上的遊戲
multiple := float64(win) / float64(bet)
if multiple >= 10 {
    dataRecorder.RecordMainGameToScript(...)
}
```

---

祝測試順利！🎉


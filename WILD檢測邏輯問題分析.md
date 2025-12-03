# WILD 檢測邏輯問題分析

## 原本的執行順序（有問題）

```
1. 生成盤面（CreaterReelDataEX）
   ↓
2. 處理 WILD 殘留（如果 WildReSpin > 0）
   - 從上一手複製 WILD 到當前盤面
   - 遞減 WildReSpin
   ↓
3. ❌ 檢測新 WILD（WildReSpin == 0 時）
   - 這時 WILD 還沒被添加！
   - 檢測不到 → NewWild = false
   - WildRemainRounds = 0
   ↓
4. 替換神秘圖騰
   ↓
5. ✅ 添加 WILD（processAddWildByReelCount）
   - 根據權重表動態添加 WILD
   ↓
6. 決定 Scatter 顏色
   ↓
7. ✅ 計算線獎（GameCheck）
   - 這時 WILD 已經存在，線獎計算正確
   ↓
8. ✅ 計算 WILD 分數（第 401-426 行）
   - 這時 WILD 已經存在，分數計算正確
   ↓
9. 記錄到腳本
   - WildRemainRounds = 0（錯誤！）
   - WildReSpin = 0（錯誤！）
```

## 計獎方面的具體問題

### ✅ 不受影響的部分

1. **線獎計算（GameCheck）**
   - ✅ **正確**：因為 `GameCheck` 在第 378 行執行，此時 WILD 已經被添加（第 352 行）
   - WILD 可以正確當作百搭符號計算連線

2. **WILD 分數計算（第 401-426 行）**
   - ✅ **正確**：因為計算分數時，WILD 已經存在於盤面上
   - 每個 WILD 位置都會正確給予分數

3. **Jackpot 觸發（processSimpleWildJackpot）**
   - ✅ **正確**：檢查時 WILD 已經存在

### ❌ 受影響的部分

#### 1. **WILD 殘留機制完全失效**

**問題流程：**
```
第一手（Spin #100）：
- processAddWildByReelCount 添加了 2 顆 WILD
- 但檢測時（第 3 步）WILD 還沒被添加
- NewWild = false（錯誤！）
- WildRemainRounds = 0（錯誤！）
- WildReSpin = 0（錯誤！）

第二手（Spin #101）：
- 因為 NewWild = false，不會設置 WildReSpin
- 上一手的 WILD 不會被複製到當前盤面
- 玩家損失了 WILD 殘留的價值！
```

**影響：**
- ❌ WILD 不會停留 3 手（WildReSpinNum = 3）
- ❌ 玩家無法享受 WILD 殘留帶來的連續中獎機會
- ❌ **RTP 降低**：因為 WILD 殘留是遊戲設計的重要機制

#### 2. **統計數據錯誤**

**問題：**
- `WildRemainRounds` 永遠是 0 或 1，不會累積到 2、3、4...
- `WildReSpin` 永遠是 0，不會顯示 1、2（殘留次數）
- `RecordNewWildAppearance` 永遠記錄 false

**影響：**
- ❌ 無法正確統計 WILD 殘留局數
- ❌ 無法分析 WILD 機制對 RTP 的貢獻
- ❌ 腳本播放器無法正確顯示 WILD 殘留狀態

#### 3. **腳本記錄錯誤**

**問題：**
```json
{
  "wild_remain_rounds": 0,  // ❌ 應該是 1、2、3...
  "wild_respin": 0,         // ❌ 應該是 1、2（剩餘停留次數）
  "score_grid": [...]       // ✅ 分數是對的（因為計算時 WILD 已存在）
}
```

**影響：**
- ❌ 播放器無法正確重現 WILD 殘留效果
- ❌ 無法測試連續播放時 WILD 的表現
- ❌ 無法驗證 WILD 殘留機制的正確性

## 修正後的執行順序（正確）

```
1. 生成盤面（CreaterReelDataEX）
   ↓
2. 處理 WILD 殘留（如果 WildReSpin > 0）
   - 從上一手複製 WILD 到當前盤面
   - 遞減 WildReSpin
   ↓
3. 替換神秘圖騰
   ↓
4. ✅ 添加 WILD（processAddWildByReelCount）
   - 根據權重表動態添加 WILD
   ↓
5. ✅ 檢測新 WILD（WildReSpin == 0 時）
   - 這時 WILD 已經被添加！
   - 正確檢測 → NewWild = true
   - WildRemainRounds = 1
   ↓
6. 決定 Scatter 顏色
   ↓
7. ✅ 計算線獎（GameCheck）
   ↓
8. ✅ 計算 WILD 分數
   ↓
9. ✅ 記錄到腳本
   - WildRemainRounds = 1（正確！）
   - WildReSpin = 0（正確！下一手會設置為 2）
```

## 實際影響範例

### 場景：玩家連續 3 手都有 WILD

**原本邏輯（錯誤）：**
```
Spin #100: 添加 2 顆 WILD
  - 線獎：✅ 正確（有 WILD 當百搭）
  - WILD 分數：✅ 正確（2 顆 × 分數）
  - 記錄：WildRemainRounds=0, WildReSpin=0 ❌

Spin #101: 應該有 2 顆 WILD 殘留
  - 實際：❌ 沒有 WILD（因為上一手沒記錄）
  - 線獎：❌ 錯誤（少了 WILD 百搭）
  - WILD 分數：❌ 錯誤（0 分）
  - 玩家損失：2 顆 WILD 的價值

Spin #102: 應該還有 1 顆 WILD 殘留
  - 實際：❌ 沒有 WILD
  - 玩家損失：1 顆 WILD 的價值
```

**修正後邏輯（正確）：**
```
Spin #100: 添加 2 顆 WILD
  - 線獎：✅ 正確
  - WILD 分數：✅ 正確
  - 記錄：WildRemainRounds=1, WildReSpin=0 ✅
  - 下一手設置：WildReSpin=2 ✅

Spin #101: 2 顆 WILD 殘留 + 可能新增
  - 線獎：✅ 正確（有 WILD 百搭）
  - WILD 分數：✅ 正確
  - 記錄：WildRemainRounds=2, WildReSpin=1 ✅

Spin #102: 1 顆 WILD 殘留 + 可能新增
  - 線獎：✅ 正確
  - WILD 分數：✅ 正確
  - 記錄：WildRemainRounds=3, WildReSpin=0 ✅
```

## 總結

### 原本邏輯的問題

1. **時機錯誤**：WILD 檢測在添加之前，永遠檢測不到
2. **狀態錯誤**：`NewWild`、`WildRemainRounds`、`WildReSpin` 永遠是錯誤值
3. **機制失效**：WILD 殘留機制完全無法運作
4. **RTP 降低**：玩家損失 WILD 殘留帶來的價值
5. **統計錯誤**：無法正確分析 WILD 機制

### 修正後的改善

1. ✅ **時機正確**：在添加 WILD 之後檢測
2. ✅ **狀態正確**：正確記錄 WILD 狀態
3. ✅ **機制運作**：WILD 可以正確停留 3 手
4. ✅ **RTP 正確**：符合遊戲設計的 RTP
5. ✅ **統計正確**：可以正確分析和播放

### 關鍵差異

**原本：** 檢測時機在添加之前 → 永遠檢測不到 → 機制失效  
**修正：** 檢測時機在添加之後 → 正確檢測 → 機制正常運作


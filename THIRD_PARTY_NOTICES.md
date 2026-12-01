# 第三方组件与许可

本项目源代码以 [Mozilla Public License 2.0](./LICENSE) 发布。下列第三方资源**不受** MPL-2.0 约束，各自保留原有许可证。

## 字体：HarmonyOS Sans SC

`web/public/fonts/HarmonyOS_Sans_SC_Regular.woff2`、`HarmonyOS_Sans_SC_Medium.woff2` 随前端资源一起分发（构建后位于 `dist/fonts/`，并由 Go `embed` 打包进可执行文件）。

- 版权声明：

  ```text
  Copyright 2021 Huawei Device Co., Ltd.
  ```

- 许可证：**HarmonyOS Sans Fonts License Agreement**，全文见 [`web/public/fonts/LICENSE.txt`](./web/public/fonts/LICENSE.txt)（构建产物中为 `dist/fonts/LICENSE.txt`，部署后可通过 `/fonts/LICENSE.txt` 访问）。该文件必须随字体一并分发，不得删改。
- 上游来源：华为官方 HarmonyOS Sans 字体包中的 `HarmonyOS Sans/HarmonyOS_Sans_SC/`，字重 `Regular` 与 `Medium`。

### 未做修改

许可第 2 条第 2 项禁止对字体及其任何组件做修改，因此这里**只做无损容器转换**：

```bash
fonttools ttLib.woff2 compress HarmonyOS_Sans_SC_Regular.ttf -o HarmonyOS_Sans_SC_Regular.woff2
```

- 字形轮廓、hinting、`cmap`、度量、name 表均与上游 TTF 逐表一致；
- **未子集化**，完整字符集保留；
- 转换仅改变 sfnt 的封装方式（ttf → woff2），解码后与原始 TTF 等价。

### 合规对应

| 许可条款       | 要求                                            | 落实位置                                                                               |
| -------------- | ----------------------------------------------- | -------------------------------------------------------------------------------------- |
| 第 2 条第 1 项 | 在软件中**显著声明**使用了 HarmonyOS Sans Fonts | [`README.md`](./README.md) 的“字体”一节、界面“关于”页（`web/src/views/AboutView.vue`） |
| 第 2 条第 2 项 | 不得修改字体或其任何组件                        | 仅做 ttf → woff2 无损转换，未子集化、未改轮廓（见上）                                  |
| 第 2 条第 3 项 | 不得单独分发或出售字体；随软件分发不受限        | 字体仅作为本面板的前端资源随包分发，不提供单独下载                                     |
| 第 2 条第 4 项 | 任何副本都需保留版权声明与本协议                | `web/public/fonts/LICENSE.txt` 随字体进入 `dist/fonts/` 与可执行文件                   |

### 与项目许可证的关系

字体按上述许可分发，不适用本项目的 MPL-2.0；该限制不影响使用该字体呈现的任何界面、文档或截图。

## 字体：Crysnal Mono（由 JetBrains Maple Mono 衍生）

`web/public/fonts/CrysnalMono-Regular.woff2` 随前端资源一起分发（构建后位于 `dist/fonts/`，并由 Go `embed` 打包进可执行文件），用于控制台、日志等等宽字体场景。

- 版权声明（与上游一致，未改动）：

  ```text
  Copyright 2020 The JetBrains Mono Project Authors (https://github.com/JetBrains/JetBrainsMono)
  Copyright 2022 The Maple Mono Project Authors (https://github.com/subframe7536/maple-font)
  Copyright 2025 Space Time (https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono)
  ```

- 许可证：**SIL Open Font License 1.1**，全文见 [`web/public/fonts/JetBrainsMapleMono-OFL.txt`](./web/public/fonts/JetBrainsMapleMono-OFL.txt)（构建产物中为 `dist/fonts/JetBrainsMapleMono-OFL.txt`，部署后可通过 `/fonts/JetBrainsMapleMono-OFL.txt` 访问）。该文件必须随字体一并分发，不得删改。
- 上游来源：[SpaceTimee/Fusion-JetBrainsMapleMono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono)，融合 JetBrains Mono 与 Maple Mono；基于 NL（No Ligatures）变体、字重 `Regular` 修改而来。

### 修改说明：子集化与重命名

上游字体含完整 CJK 字符集与 Nerd Font 图标，体积 5.32 MB；本面板只需要等宽西文与简体中文，因此**做了实质性修改**：

- 字符集：ASCII 可打印字符（`U+0020–U+007E`）+ GB2312 全部可解码字符（`A1A1–F7FE`，含全角标点与希腊/西里尔/假名符号区）+ `U+00A0`、`U+3000`、`U+FFFD`；布局特性（`liga`、`calt` 等）与 hinting 全部保留
- 结果：glyph 数 23771 → 7713，`cmap` 覆盖 7391 个码位，woff2 5.32 MB → 1.68 MB
- 上游本来缺 154 个 GB2312 码位（全角 ASCII `ＡＢＣ`、`１２３`、圈号 `①②` 等），子集化不会凭空生成，这些字符回落到系统等宽字体
- 名称表：`family` = `Crysnal Mono`、`full` = `Crysnal Mono Regular`、`PostScript` = `CrysnalMono-Regular`，typographic family/subfamily 同步改写；版权与许可字段保持上游原文
- 源文件 `JetBrainsMapleMono-Regular.woff2` 不再随仓库与发行物分发

子集化与改名使用 `fontTools`（`fontTools.subset.Subsetter` + `fontTools.ttLib` 直接改写 name 表），输出 `flavor = woff2`。

### 合规对应

| OFL 条款 | 要求                             | 落实位置                                                                                        |
| -------- | -------------------------------- | ----------------------------------------------------------------------------------------------- |
| 条件 2   | 任何副本都需包含版权声明与许可证 | `web/public/fonts/JetBrainsMapleMono-OFL.txt` 随字体进入 `dist/fonts/` 与可执行文件             |
| 条件 3   | 修改版不得使用保留字体名         | 已重命名为 `Crysnal Mono`，不再出现 JetBrains Mono / Maple Mono 保留名                          |
| 条件 5   | 字体须整体按 OFL 分发            | 字体按 OFL-1.1 分发，不适用本项目的 MPL-2.0                                                     |

# 开发者指南

欢迎参与 **VidGlyph · 字映** 的开发！本文档涵盖项目工程结构、Go 与前端联调规范及质量门禁。

---

## 1. 核心目录职责

| 路径 | 职责说明 |
| :--- | :--- |
| `main.go` | Wails v3 应用入口、嵌入 `all:dist` 前端产物、注册 Go Services 与 `LocalMediaMiddleware` |
| `internal/service/` | 6 大核心 Go 服务（`System` / `Video` / `Pipeline` / `Storage` / `Keyring` / `File`）及单元测试 |
| `internal/media/` | `/local-media` HTTP Range 本地视频流式中间件与单测 |
| `build/` & `Taskfile.yml` | Wails v3 开发模式配置（`build/config.yml`）、跨平台图标与构建任务 |
| `src/bindings/` | `wails3 generate bindings` 自动生成的 Go → TypeScript 绑定（勿手动修改） |
| `src/services/wailsBridge.ts` | 封装 Wails v3 强类型绑定调用与事件监听 |
| `src/components/` | Obsidian Optical Studio 桌面 UI 组件（工作台、流水线、工程库、设置等） |

---

## 2. 新增 Go 服务方法的标准流程

1. 在 `internal/service/` 中添加导出方法与对应单元测试（`*_test.go`）。
2. 重新生成 TypeScript 绑定：
   ```bash
   wails3 generate bindings -ts -d src/bindings
   ```
3. 在 `src/services/wailsBridge.ts` 中封装前端调用接口并按需透出到 `src/services/nativeBridge.ts`。
4. 运行双端测试验证：
   ```bash
   pnpm test
   pnpm test:go
   ```

---

## 3. UI 样式规范（Obsidian Optical Studio）

- 全局设计 Token 统一维护在 `src/assets/styles/_variables.scss`（黑曜石底色 `#090A0F`、天际蓝主色 `#38BDF8`、靛紫 `#818CF8`、翡翠绿 `#10B981`）。
- 组件内优先编写语义化 scoped SCSS（`vg-*` / `nle-*` 前缀），避免依赖未安装的外部原子类框架。

---

## 4. 图标资产更新流程

修改 `public/logo.svg` 后，可执行以下命令一次性同步全平台 PNG / ICNS / ICO：

```bash
rsvg-convert -w 1024 -h 1024 public/logo.svg -o build/appicon.png
rsvg-convert -w 512 -h 512 public/logo.svg -o public/icon.png
cp public/icon.png docs/public/logo.png
cp public/logo.svg docs/public/logo.svg
wails3 generate icons -input build/appicon.png -macfilename build/darwin/icons.icns -windowsfilename build/windows/icon.ico
cp build/windows/icon.ico public/favicon.ico
```

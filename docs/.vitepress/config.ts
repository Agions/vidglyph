import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'VidGlyph · 字映',
  description: '本地优先的 Go 原生视频硬字幕光学解析与多轨精编工坊',
  lang: 'zh-CN',
  base: process.env.GITHUB_ACTIONS ? '/vidglyph/' : '/',
  cleanUrls: true,
  appearance: 'dark',

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/logo.svg' }],
    ['link', { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }],
  ],

  themeConfig: {
    logo: '/logo.svg',
    siteTitle: 'VidGlyph · 字映',

    search: {
      provider: 'local',
    },

    nav: [
      { text: '使用指南', link: '/guide/getting-started' },
      { text: '系统架构', link: '/architecture' },
      { text: 'API 参考', link: '/api/commands' },
      { text: '开发者指南', link: '/developer-guide' },
      { text: '更新日志', link: '/changelog' },
    ],

    sidebar: {
      '/guide/': [
        {
          text: '用户指南',
          items: [
            { text: '快速开始', link: '/guide/getting-started' },
            { text: '工作流指南', link: '/guide/workflow' },
            { text: 'OCR 识别引擎', link: '/guide/ocr-engines' },
            { text: 'ROI 选区配置', link: '/guide/roi' },
            { text: '导出格式说明', link: '/guide/export-formats' },
            { text: '键盘快捷键', link: '/guide/shortcuts' },
            { text: '常见问题 FAQ', link: '/guide/faq' },
          ],
        },
      ],
      '/api/': [
        {
          text: 'Go 服务与核心 API',
          items: [
            { text: 'Go Services 绑定', link: '/api/commands' },
            { text: 'Pipeline 管线引擎', link: '/api/pipeline' },
            { text: 'SceneDetect 场景检测', link: '/api/scene-detect' },
            { text: 'Calibrator 时间轴校准', link: '/api/calibrator' },
            { text: 'Exporter 字幕导出器', link: '/api/exporter' },
          ],
        },
      ],
      '/': [
        { text: '快速开始', link: '/guide/getting-started' },
        { text: '系统架构', link: '/architecture' },
        { text: 'Go Services API', link: '/api/commands' },
        { text: '开发者指南', link: '/developer-guide' },
        { text: '更新日志', link: '/changelog' },
      ],
    },

    socialLinks: [
      { icon: 'github', link: 'https://github.com/Agions/vidglyph' },
    ],

    footer: {
      message: '基于 Wails v3 + Go + Vue 3 构建 · Released under the MIT License.',
      copyright: 'Copyright © 2026 Agions',
    },

    editLink: {
      pattern: 'https://github.com/Agions/vidglyph/edit/main/docs/:path',
      text: '在 GitHub 上编辑此页',
    },
  },

  markdown: {
    lineNumbers: true,
  },
})

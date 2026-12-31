/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        // 主色走 CSS 变量，可在「账号设置 → 外观」里换主题色，10 个色阶由 JS 计算
        // 默认科技蓝 #1E6FD9
        brand: {
          50: 'rgb(var(--brand-50) / <alpha-value>)',
          100: 'rgb(var(--brand-100) / <alpha-value>)',
          200: 'rgb(var(--brand-200) / <alpha-value>)',
          300: 'rgb(var(--brand-300) / <alpha-value>)',
          400: 'rgb(var(--brand-400) / <alpha-value>)',
          500: 'rgb(var(--brand-500) / <alpha-value>)',
          600: 'rgb(var(--brand-600) / <alpha-value>)',
          700: 'rgb(var(--brand-700) / <alpha-value>)',
          800: 'rgb(var(--brand-800) / <alpha-value>)',
          900: 'rgb(var(--brand-900) / <alpha-value>)'
        },
        // 冷调蓝灰中性色
        ink: {
          50: '#f5f8fc',
          100: '#edf2f8',
          200: '#e3eaf3',
          300: '#cfd9e7',
          400: '#9baac0',
          500: '#6b7c93',
          600: '#4e5c71',
          700: '#3a4657',
          800: '#26303d',
          900: '#16202e'
        },
        // 浅蓝辅助
        blue: {
          50: '#e8f2fe',
          100: '#d6e8fd',
          200: '#b6d3fb'
        },
        // 暖橙黄点睛
        accent: {
          50: '#fff9eb',
          100: '#fef3dc',
          200: '#fae3af',
          500: '#f5a623',
          600: '#d6890f',
          700: '#a96708'
        },
        // 成功 / 危险语义（绿只用于 AC / 成功）
        ok: {
          50: '#eafaf1',
          100: '#d3f5e0',
          600: '#12a150',
          700: '#0d7d3e'
        },
        err: {
          50: '#fdeef2',
          100: '#fbd5de',
          600: '#e11d48',
          700: '#be123c'
        }
      },
      fontFamily: {
        sans: [
          '-apple-system',
          'BlinkMacSystemFont',
          'Segoe UI',
          'PingFang SC',
          'Hiragino Sans GB',
          'Microsoft YaHei',
          'system-ui',
          'sans-serif'
        ],
        mono: ['"JetBrains Mono"', 'Menlo', 'Consolas', '"Courier New"', 'monospace']
      },
      boxShadow: {
        // 外卡：白底细边 + 柔和多层投影；内嵌面板一律不加投影
        card: '0 1px 2px rgba(16, 24, 40, 0.04), 0 8px 24px -12px rgba(16, 42, 84, 0.12)',
        'card-hover': '0 2px 6px rgba(16, 24, 40, 0.05), 0 18px 36px -18px rgba(16, 42, 84, 0.20)',
        pop: '0 12px 32px -8px rgba(16, 42, 84, 0.24), 0 2px 8px rgba(16, 24, 40, 0.06)'
      },
      borderRadius: {
        none: '0px',
        sm: '8px',
        DEFAULT: '10px',
        md: '10px',
        lg: '12px',
        xl: '14px',
        '2xl': '16px',
        '3xl': '20px',
        full: '9999px'
      },
      transitionTimingFunction: {
        swift: 'cubic-bezier(0.2, 0, 0, 1)'
      },
      transitionDuration: {
        150: '150ms',
        180: '180ms',
        200: '200ms'
      }
    }
  },
  plugins: []
}

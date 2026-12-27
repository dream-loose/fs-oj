/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        // 主色走 CSS 变量，可以在「账号设置 → 外观」里换主题色，10 个色阶由 JS 计算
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
        ink: {
          50: '#f7f8f9',
          100: '#eef0f2',
          200: '#dfe3e6',
          300: '#c4cacf',
          400: '#9aa3ab',
          500: '#6b757e',
          600: '#4d565e',
          700: '#3a4249',
          800: '#262c31',
          900: '#1a1f23'
        }
      },
      fontFamily: {
        mono: ['"JetBrains Mono"', 'Menlo', 'Consolas', '"Courier New"', 'monospace']
      },
      boxShadow: {
        // 外卡：白底细边 + 很轻的一层投影；内嵌面板一律不加投影
        card: '0 1px 2px rgba(16, 24, 40, 0.04), 0 2px 6px rgba(16, 24, 40, 0.025)',
        'card-hover': '0 2px 6px rgba(16, 24, 40, 0.06), 0 6px 18px rgba(16, 24, 40, 0.04)',
        pop: '0 10px 28px rgba(16, 24, 40, 0.12), 0 2px 6px rgba(16, 24, 40, 0.05)'
      },
      borderRadius: {
        DEFAULT: '4px'
      }
    }
  },
  plugins: []
}

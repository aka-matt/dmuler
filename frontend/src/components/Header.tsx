import { ThemeToggle } from './ThemeToggle';

interface HeaderProps {
  theme: 'light' | 'dark' | 'system';
  onThemeChange: (theme: 'light' | 'dark' | 'system') => void;
}

export function Header({ theme, onThemeChange }: HeaderProps) {
  return (
    <header className="h-14 px-6 flex items-center justify-between backdrop-blur-xl bg-white/70 dark:bg-gray-900/70 border-b border-white/30 dark:border-gray-700/30">
      <div className="flex items-center gap-3">
        <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center text-white font-bold text-sm">
          M
        </div>
        <span className="text-lg font-semibold text-gray-800 dark:text-gray-100">dmuler</span>
        <span className="text-xs text-gray-500 dark:text-gray-400">MuleSoft Assistant</span>
      </div>
      <ThemeToggle theme={theme} onChange={onThemeChange} />
    </header>
  );
}

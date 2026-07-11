import { useState, useEffect } from 'react';
import { Header } from './components/Header';
import { ActionBar } from './components/ActionBar';
import { ResultsPanel } from './components/ResultsPanel';

type Theme = 'light' | 'dark' | 'system';

interface Finding {
  severity: 'error' | 'warning' | 'suggestion';
  category: string;
  message: string;
  file: string;
  line: number;
}

function App() {
  const [theme, setTheme] = useState<Theme>(() => {
    return (localStorage.getItem('dmuler-theme') as Theme) || 'system';
  });
  const [findings, setFindings] = useState<Finding[]>([]);
  const [isAnalyzing, setIsAnalyzing] = useState(false);
  const [lastPath, setLastPath] = useState<string>('');

  // Apply theme class to document
  useEffect(() => {
    const root = document.documentElement;
    if (theme === 'system') {
      const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
      root.classList.toggle('dark', prefersDark);
    } else {
      root.classList.toggle('dark', theme === 'dark');
    }
    localStorage.setItem('dmuler-theme', theme);
  }, [theme]);

  const handleAnalyze = async (path: string) => {
    setIsAnalyzing(true);
    setLastPath(path); // Store the path for rescan
    try {
      // Call Wails backend
      const wails = (window as any).go?.main?.App;
      if (wails?.AnalyzeProject) {
        const result = await wails.AnalyzeProject(path) as Finding[];
        setFindings(result);
      }
    } catch (err) {
      console.error('Analysis failed:', err);
    } finally {
      setIsAnalyzing(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950 transition-colors">
      <Header theme={theme} onThemeChange={setTheme} />
      <ActionBar onAnalyze={handleAnalyze} onRescan={() => lastPath && handleAnalyze(lastPath)} isAnalyzing={isAnalyzing} lastPath={lastPath} />
      <main className="h-[calc(100vh-8rem)] overflow-auto">
        <ResultsPanel findings={findings} isLoading={isAnalyzing} />
      </main>
    </div>
  );
}

export default App;

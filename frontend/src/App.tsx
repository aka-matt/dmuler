import { useState } from 'react';
import { Header } from './components/Header';
import { ActionBar } from './components/ActionBar';
import { ResultsPanel } from './components/ResultsPanel';

interface Finding {
  severity: 'error' | 'warning' | 'suggestion';
  category: string;
  message: string;
  file: string;
  line: number;
}

function App() {
  const [theme, setTheme] = useState<'light' | 'dark' | 'system'>('system');
  const [findings, setFindings] = useState<Finding[]>([]);
  const [isAnalyzing, setIsAnalyzing] = useState(false);
  const [lastPath, setLastPath] = useState<string>('');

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

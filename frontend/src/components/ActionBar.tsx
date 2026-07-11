import { useState } from 'react';

interface ActionBarProps {
  onAnalyze: (path: string) => void;
  onRescan: () => void;
  isAnalyzing: boolean;
}

// Wails type definition
interface WailsGo {
  main: {
    App: {
      SelectDirectory(): Promise<string>;
      AnalyzeProject(path: string): Promise<unknown[]>;
    };
  };
}

declare global {
  interface Window {
    go?: WailsGo;
  }
}

export function ActionBar({ onAnalyze, onRescan, isAnalyzing }: ActionBarProps) {
  const [lastPath, setLastPath] = useState<string>('');

  const handleOpenFolder = async () => {
    // Use window.go to call Wails backend
    if (window.go) {
      const path = await window.go.main.App.SelectDirectory();
      if (path) {
        setLastPath(path);
        onAnalyze(path);
      }
    }
  };

  return (
    <div className="p-6 flex gap-4 items-center">
      <button
        onClick={handleOpenFolder}
        disabled={isAnalyzing}
        className="px-5 py-2.5 rounded-xl bg-gradient-to-r from-blue-500 to-blue-600 text-white font-medium shadow-lg shadow-blue-500/30 hover:shadow-xl hover:shadow-blue-500/40 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
      >
        <span className="text-lg">📂</span>
        Open Folder
      </button>
      <button
        onClick={onRescan}
        disabled={isAnalyzing || !lastPath}
        className="px-5 py-2.5 rounded-xl bg-gray-100 dark:bg-gray-800 text-gray-700 dark:text-gray-200 font-medium hover:bg-gray-200 dark:hover:bg-gray-700 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
      >
        <span className="text-lg">🔄</span>
        Rescan
      </button>
      {lastPath && (
        <span className="text-sm text-gray-500 dark:text-gray-400 truncate max-w-xs">
          {lastPath}
        </span>
      )}
    </div>
  );
}
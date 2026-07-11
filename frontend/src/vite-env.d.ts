/// <reference types="vite/client" />

interface WailsWindow {
  go: {
    main: {
      App: {
        SelectDirectory(): Promise<string>;
        AnalyzeProject(path: string): Promise<Array<{
          severity: 'error' | 'warning' | 'suggestion';
          category: string;
          message: string;
          file: string;
          line: number;
        }>>;
      };
    };
  };
}

declare global {
  interface Window extends WailsWindow {}
}

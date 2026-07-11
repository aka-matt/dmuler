import { FindingCard } from './FindingCard';

interface Finding {
  severity: 'error' | 'warning' | 'suggestion';
  category: string;
  message: string;
  file: string;
  line: number;
}

interface ResultsPanelProps {
  findings: Finding[];
  isLoading: boolean;
}

export function ResultsPanel({ findings, isLoading }: ResultsPanelProps) {
  if (isLoading) {
    return (
      <div className="p-6 flex items-center justify-center">
        <div className="flex flex-col items-center gap-3">
          <div className="w-10 h-10 border-4 border-blue-500 border-t-transparent rounded-full animate-spin" />
          <span className="text-gray-500 dark:text-gray-400">Analyzing project...</span>
        </div>
      </div>
    );
  }

  const grouped = {
    error: findings.filter(f => f.severity === 'error'),
    warning: findings.filter(f => f.severity === 'warning'),
    suggestion: findings.filter(f => f.severity === 'suggestion'),
  };

  if (findings.length === 0) {
    return (
      <div className="p-6 flex items-center justify-center">
        <div className="text-center text-gray-500 dark:text-gray-400">
          <span className="text-4xl">✨</span>
          <p className="mt-2">No issues found. Your Mule project looks good!</p>
        </div>
      </div>
    );
  }

  return (
    <div className="p-6 space-y-6 overflow-auto">
      {grouped.error.length > 0 && (
        <section>
          <h2 className="text-lg font-semibold text-red-600 dark:text-red-400 mb-3 flex items-center gap-2">
            🔴 Critical Issues ({grouped.error.length})
          </h2>
          <div className="space-y-3">
            {grouped.error.map((f, i) => (
              <FindingCard key={i} {...f} />
            ))}
          </div>
        </section>
      )}

      {grouped.warning.length > 0 && (
        <section>
          <h2 className="text-lg font-semibold text-yellow-600 dark:text-yellow-400 mb-3 flex items-center gap-2">
            🟡 Warnings ({grouped.warning.length})
          </h2>
          <div className="space-y-3">
            {grouped.warning.map((f, i) => (
              <FindingCard key={i} {...f} />
            ))}
          </div>
        </section>
      )}

      {grouped.suggestion.length > 0 && (
        <section>
          <h2 className="text-lg font-semibold text-green-600 dark:text-green-400 mb-3 flex items-center gap-2">
            🟢 Suggestions ({grouped.suggestion.length})
          </h2>
          <div className="space-y-3">
            {grouped.suggestion.map((f, i) => (
              <FindingCard key={i} {...f} />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
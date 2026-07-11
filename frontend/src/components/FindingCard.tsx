interface FindingCardProps {
  severity: 'error' | 'warning' | 'suggestion';
  category: string;
  message: string;
  file: string;
  line: number;
}

const severityConfig = {
  error: { icon: '🔴', label: 'Error', bg: 'bg-red-50 dark:bg-red-900/20', border: 'border-red-200 dark:border-red-800' },
  warning: { icon: '🟡', label: 'Warning', bg: 'bg-yellow-50 dark:bg-yellow-900/20', border: 'border-yellow-200 dark:border-yellow-800' },
  suggestion: { icon: '🟢', label: 'Suggestion', bg: 'bg-green-50 dark:bg-green-900/20', border: 'border-green-200 dark:border-green-800' },
};

export function FindingCard({ severity, category, message, file, line }: FindingCardProps) {
  const config = severityConfig[severity];

  return (
    <div className={`p-4 rounded-xl ${config.bg} border ${config.border} backdrop-blur-sm`}>
      <div className="flex items-start gap-3">
        <span className="text-xl">{config.icon}</span>
        <div className="flex-1 min-w-0">
          <p className="text-sm font-medium text-gray-800 dark:text-gray-100">{message}</p>
          <p className="text-xs text-gray-500 dark:text-gray-400 mt-1">
            <span className="uppercase">{category}</span> • {file}:{line}
          </p>
        </div>
      </div>
    </div>
  );
}
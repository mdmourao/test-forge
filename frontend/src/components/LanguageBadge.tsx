interface Props {
  language: 'java' | 'golang' | 'python';
  className?: string;
}

const languageConfig = {
  java: { label: 'Java', color: 'bg-orange-100 text-orange-800' },
  golang: { label: 'Go', color: 'bg-cyan-100 text-cyan-800' },
  python: { label: 'Python', color: 'bg-yellow-100 text-yellow-800' },
};

export default function LanguageBadge({ language, className = '' }: Props) {
  const config = languageConfig[language] || { label: language, color: 'bg-gray-100 text-gray-800' };

  return (
    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${config.color} ${className}`}>
      {config.label}
    </span>
  );
}

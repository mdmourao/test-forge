import type { Submission } from '../api/client';
import { CheckCircle, XCircle, Clock, Loader2, AlertTriangle } from 'lucide-react';

interface Props {
  status: Submission['status'];
  className?: string;
}

export default function StatusBadge({ status, className = '' }: Props) {
  const config = {
    submitted: { icon: Clock, label: 'Submitted', color: 'bg-gray-100 text-gray-700' },
    building: { icon: Loader2, label: 'Building...', color: 'bg-blue-100 text-blue-700' },
    validated: { icon: CheckCircle, label: 'Validated', color: 'bg-green-100 text-green-700' },
    failed: { icon: XCircle, label: 'Failed', color: 'bg-red-100 text-red-700' },
    timeout: { icon: AlertTriangle, label: 'Timeout', color: 'bg-yellow-100 text-yellow-700' },
    error: { icon: AlertTriangle, label: 'Error', color: 'bg-red-100 text-red-700' },
  };

  const { icon: Icon, label, color } = config[status] || config.error;

  return (
    <span className={`inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium ${color} ${className}`}>
      <Icon className={`h-3.5 w-3.5 ${status === 'building' ? 'animate-spin' : ''}`} />
      {label}
    </span>
  );
}

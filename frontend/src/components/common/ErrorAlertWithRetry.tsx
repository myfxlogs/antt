import { Alert, Button } from 'antd';

type Props = {
  message: string;
  onRetry: () => void;
  retryLabel?: string;
  className?: string;
};

export default function ErrorAlertWithRetry({ message, onRetry, retryLabel = '重试', className }: Props) {
  if (!message) return null;
  return (
    <Alert
      className={className}
      type="error"
      showIcon
      message={message}
      action={<Button size="small" onClick={onRetry}>{retryLabel}</Button>}
    />
  );
}

import { useState, useCallback, useRef, useEffect } from 'react';

export type VerificationType = 'phone-login' | 'phone-register' | 'email-login' | 'email-register';

interface UseVerificationOptions {
  onSend: () => Promise<void>;
  countdown?: number;
}

export function useVerification({ onSend, countdown = 60 }: UseVerificationOptions) {
  const [sending, setSending] = useState(false);
  const [seconds, setSeconds] = useState(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const handleSend = useCallback(async () => {
    if (sending || seconds > 0) return;

    try {
      setSending(true);
      await onSend();
      setSeconds(countdown);
    } catch (error) {
      throw error;
    } finally {
      setSending(false);
    }
  }, [sending, seconds, onSend, countdown]);

  useEffect(() => {
    if (seconds > 0) {
      timerRef.current = setTimeout(() => {
        setSeconds((s) => s - 1);
      }, 1000);
    }

    return () => {
      if (timerRef.current) {
        clearTimeout(timerRef.current);
      }
    };
  }, [seconds]);

  const canSend = !sending && seconds === 0;
  const buttonText = seconds > 0 ? `${seconds}秒后重试` : '发送验证码';

  return {
    sending,
    seconds,
    canSend,
    buttonText,
    handleSend,
  };
}

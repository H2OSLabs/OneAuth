import React from 'react';
import { Spin } from 'antd';

interface ThemedLoadingProps {
  message?: string;
  fullScreen?: boolean;
}

export const ThemedLoading: React.FC<ThemedLoadingProps> = ({
  message = '加载中...',
  fullScreen = false,
}) => {
  const content = (
    <div className="auth-loading">
      <Spin size="large" />
      {message ? <div className="auth-loading-text">{message}</div> : null}
    </div>
  );

  if (fullScreen) {
    return (
      <div className="auth-layout">
        <div className="auth-content">{content}</div>
      </div>
    );
  }

  return content;
};

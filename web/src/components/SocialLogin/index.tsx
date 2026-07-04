import React from 'react';
import { Button } from 'antd';
import { GoogleOutlined, GithubOutlined } from '@ant-design/icons';
// 简单的 WeChat 图标占位（可替换为正式 SVG）
const WeChatIcon = () => (
  <span style={{ fontWeight: 600, fontSize: 14 }}>微信</span>
);

interface SocialLoginProps {
  flow: any;
}

export const SocialLogin: React.FC<SocialLoginProps> = ({ flow }) => {
  if (!flow) return null;

  // 从 flow 中提取社交登录节点
  const oidcNodes = flow.ui?.nodes?.filter((node: any) =>
    node.group === 'oidc'
  ) || [];

  // 调试：打印所有 OIDC 节点的关键信息，帮助确认 action/method/value
  if (oidcNodes.length) {
    // 只在首次渲染时打印（通过添加一个自定义属性标记）
    if (!(window as any).__printedOidcNodes) {
      (window as any).__printedOidcNodes = true;
      console.group('[SocialLogin] OIDC provider nodes');
      oidcNodes.forEach((n: any) => {
        console.log({
          provider: n.attributes?.value,
          name: n.attributes?.name,
          method: n.attributes?.method,
          action: n.attributes?.action,
          nodeType: n.type,
        });
      });
      console.groupEnd();
    }
  }

  const handleSocialLogin = (provider: string) => {
    const node = oidcNodes.find((n: any) => n.attributes.value === provider);
    if (!node) return;

    // Kratos OIDC 节点不在 node.attributes.action/method 中，统一使用 flow.ui.action/flow.ui.method
    const action = flow?.ui?.action;
    const method = flow?.ui?.method || 'POST';
    if (!action) {
      console.error('[SocialLogin] Missing flow.ui.action; cannot submit OIDC request');
      return;
    }

    const form = document.createElement('form');
    form.method = method;
    form.action = action;

    // provider hidden input
    const providerInput = document.createElement('input');
    providerInput.type = 'hidden';
    providerInput.name = node.attributes.name;
    providerInput.value = provider;
    form.appendChild(providerInput);

    // csrf token
    const csrfNode = flow.ui.nodes.find((n: any) => n.attributes.name === 'csrf_token');
    if (csrfNode) {
      const csrf = document.createElement('input');
      csrf.type = 'hidden';
      csrf.name = 'csrf_token';
      csrf.value = csrfNode.attributes.value;
      form.appendChild(csrf);
    }

    document.body.appendChild(form);
    form.submit();
  };

  return (
    <div className="social-login">
      <div className="text-center my-6">
        <span className="text-gray-500">或使用以下方式登录</span>
      </div>

      <div className="flex flex-wrap gap-2">
        {oidcNodes.map((node: any) => {
          const provider = node.attributes.value;
          let label = provider;
          let icon: React.ReactNode = null;
          if (provider === 'google') {
            label = 'Google';
            icon = <GoogleOutlined />;
          } else if (provider === 'github') {
            label = 'GitHub';
            icon = <GithubOutlined />;
          } else if (provider === 'wechat') {
            label = '微信';
            icon = <WeChatIcon />;
          }
          return (
            <Button
              key={provider}
              icon={icon}
              size="large"
              className="flex-1"
              onClick={() => handleSocialLogin(provider)}
            >
              {label}
            </Button>
          );
        })}
      </div>
    </div>
  );
};

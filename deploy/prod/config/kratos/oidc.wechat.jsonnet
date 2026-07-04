local c = std.extVar('claims');

// WeChat via Hydra mapping.
// Hydra ID Token includes at least sub. We inject nickname & picture through consent accept session.id_token.
// Traits strategy: username derived from sub; store wechat details under traits.wechat
{
  identity: {
    traits: {
      email: null,
      username: (c.sub) + '@wechat',
      wechat: {
        sub: c.sub,
        nickname: c.nickname,
        avatar: c.picture,
      },
      name: {
        first: c.nickname,
        last: '',
      },
      avatar: c.picture,
    },
  },
}

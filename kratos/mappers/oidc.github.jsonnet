local claims = std.extVar('claims');

{
  identity: {
    traits: {
      email: claims.email,
      [if 'name' in claims then 'name' else null]: { first: claims.name, last: '' },
      username: claims.preferred_username,
    },
  },
}

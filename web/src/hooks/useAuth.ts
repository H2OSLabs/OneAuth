import { useState, useEffect } from 'react';
import { whoami, logout as kratosLogout } from '../services/kratos';
import type { Session } from '@ory/kratos-client';

export function useAuth() {
  const [session, setSession] = useState<Session | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    checkSession();
  }, []);

  async function checkSession() {
    try {
      const data = await whoami();
      setSession(data);
    } catch (error) {
      setSession(null);
    } finally {
      setLoading(false);
    }
  }

  async function logout() {
    try {
      await kratosLogout();
      setSession(null);
      window.location.href = '/login';
    } catch (error) {
      console.error('Logout failed:', error);
    }
  }

  return {
    session,
    identity: session?.identity,
    isAuthenticated: !!session,
    loading,
    refetch: checkSession,
    logout,
    authMethods: session?.authentication_methods || [],
    aal: session?.authenticator_assurance_level || 'aal1',
  };
}

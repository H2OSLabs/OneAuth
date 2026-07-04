import { useState, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import type { ClientUIConfig } from '../types/ui-config';

export function useServerUIConfig() {
    const [config, setConfig] = useState<ClientUIConfig | null>(null);
    const [loading, setLoading] = useState(true);
    const [searchParams] = useSearchParams();

    useEffect(() => {
        async function fetchConfig() {
            try {
                const loginChallenge = searchParams.get('login_challenge');
                const clientId = searchParams.get('client_id');

                let url = '/api/public/ui-config';
                const params = new URLSearchParams();
                if (loginChallenge) params.append('login_challenge', loginChallenge);
                if (clientId) params.append('client_id', clientId);

                if (params.toString()) {
                    url += `?${params.toString()}`;
                }

                const response = await fetch(url);
                if (response.ok) {
                    const data = await response.json();
                    setConfig(data);
                } else {
                    console.error('Failed to fetch UI config');
                }
            } catch (error) {
                console.error('Error fetching UI config:', error);
            } finally {
                setLoading(false);
            }
        }

        fetchConfig();
    }, [searchParams]);

    return { config, loading };
}

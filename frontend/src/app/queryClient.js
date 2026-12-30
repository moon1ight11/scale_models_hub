import { QueryClient } from '@tanstack/react-query';

export const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            refetchOnWindowFocus: false,
            retry: (failureCount, err) => {
                if (err?.status && err.status >= 400 && err.status < 500) return false;
                return failureCount < 2;
            },
        },
    },
});

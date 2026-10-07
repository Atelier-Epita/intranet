import { createContext, type ReactNode, useContext } from 'react';
import type { Me } from '../api/types';

export interface Session {
  me: Me;
  can: (permission?: string) => boolean;
}

const SessionContext = createContext<Session | null>(null);

export function SessionProvider({ value, children }: { value: Session; children: ReactNode }) {
  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

/** Current user and permission helper of the private app. */
export function useSession(): Session {
  const session = useContext(SessionContext);
  if (!session) throw new Error('useSession must be used inside SessionProvider');
  return session;
}

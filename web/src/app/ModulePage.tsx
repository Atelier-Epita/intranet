import { useTranslation } from 'react-i18next';
import { ComingSoon } from '../components/ComingSoon';
import type { ModuleKey } from './nav';

/** Placeholder page of a module. */
export function ModulePage({ module }: { module: ModuleKey }) {
  const { t } = useTranslation();
  return <ComingSoon title={t(`app.modules.${module}`)} />;
}

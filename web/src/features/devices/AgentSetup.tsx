import { useTranslation } from 'react-i18next';
import { publicApiUrl } from '../../api/config';
import type { Device } from '../../api/deviceTypes';
import { SecretReveal } from '../../components/SecretReveal';
import { AGENT_KINDS } from './queries';

/** Environment of the reference agent (`services/devices/cmd/devices-agent`). */
export function agentEnv(apiKey: string, apiUrl = publicApiUrl()): string {
  return [
    `DEVICES_API_URL=${apiUrl}`,
    `DEVICES_API_KEY=${apiKey}`,
    'DEVICES_AGENT_DRIVER=mock',
    'DEVICES_AGENT_OUTPUT=-',
  ].join('\n');
}

export const AGENT_BUILD =
  'GOOS=linux GOARCH=arm64 go build -o devices-agent ./services/devices/cmd/devices-agent';

/** New device API key (shown once) with the agent setup instructions. */
export function AgentSetup({ device, apiKey }: { device: Device; apiKey: string }) {
  const { t } = useTranslation();
  const agent = AGENT_KINDS.includes(device.kind);
  return (
    <section aria-labelledby="agent-setup-title" className="section">
      <h3 id="agent-setup-title">{t('devices.setup.title', { name: device.name })}</h3>
      <SecretReveal label={t('devices.setup.key')} value={apiKey} />
      <p>{agent ? t('devices.setup.agentIntro') : t('devices.setup.optionalIntro')}</p>
      <ol>
        <li>
          {t('devices.setup.build')}
          <pre>
            <code>{AGENT_BUILD}</code>
          </pre>
        </li>
        <li>
          {t('devices.setup.env')}
          <pre>
            <code>{agentEnv(t('devices.setup.keyPlaceholder'))}</code>
          </pre>
        </li>
        <li>{t('devices.setup.run')}</li>
      </ol>
      <p className="muted hint">{t('devices.setup.service')}</p>
    </section>
  );
}

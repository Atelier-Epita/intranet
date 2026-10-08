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

function Code({ children }: { children: string }) {
  return (
    <pre className="mt-2 overflow-x-auto rounded-lg bg-secondary p-3 font-mono text-secondary text-xs ring-1 ring-secondary">
      <code>{children}</code>
    </pre>
  );
}

/** New device API key (shown once) with the agent setup instructions. */
export function AgentSetup({ device, apiKey }: { device: Device; apiKey: string }) {
  const { t } = useTranslation();
  const agent = AGENT_KINDS.includes(device.kind);
  return (
    <section aria-labelledby="agent-setup-title" className="flex flex-col gap-4" data-ui>
      <h3 id="agent-setup-title" className="font-semibold text-md text-primary">
        {t('devices.setup.title', { name: device.name })}
      </h3>
      <SecretReveal label={t('devices.setup.key')} value={apiKey} />
      <p className="text-secondary text-sm">
        {agent ? t('devices.setup.agentIntro') : t('devices.setup.optionalIntro')}
      </p>
      <ol className="flex list-decimal flex-col gap-3 pl-5 text-secondary text-sm">
        <li>
          {t('devices.setup.build')}
          <Code>{AGENT_BUILD}</Code>
        </li>
        <li>
          {t('devices.setup.env')}
          <Code>{agentEnv(t('devices.setup.keyPlaceholder'))}</Code>
        </li>
        <li>{t('devices.setup.run')}</li>
      </ol>
      <p className="text-sm text-tertiary">{t('devices.setup.service')}</p>
    </section>
  );
}

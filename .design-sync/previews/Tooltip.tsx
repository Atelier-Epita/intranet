import { Button, Tooltip } from '@atelier/web';
import { TooltipTrigger } from 'react-aria-components';

const box = { padding: '56px 120px 8px', display: 'flex', justifyContent: 'center' } as const;

export const Default = () => (
  <div style={box}>
    <Tooltip title="Exporter en CSV" defaultOpen>
      <Button color="secondary" size="sm">Exporter</Button>
    </Tooltip>
  </div>
);

export const WithDescription = () => (
  <div style={{ padding: '8px 120px 96px', display: 'flex', justifyContent: 'center' }}>
    <Tooltip title="Archiver le dossier" description="Le dossier restera consultable mais ne sera plus modifiable." placement="bottom" arrow defaultOpen>
      <Button color="secondary" size="sm">Archiver</Button>
    </Tooltip>
  </div>
);

export const Bottom = () => (
  <div style={{ padding: '8px 120px 64px', display: 'flex', justifyContent: 'center' }}>
    <Tooltip title="Voir l'historique" placement="bottom" arrow defaultOpen>
      <Button color="tertiary" size="sm">Historique</Button>
    </Tooltip>
  </div>
);

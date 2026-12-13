import { Notice } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 12, width: 420 } as const;

export const Tones = () => (
  <div style={col}>
    <Notice tone="info">Les notes de frais sont traitées chaque vendredi.</Notice>
    <Notice tone="warning">Votre justificatif expire dans 3 jours.</Notice>
    <Notice tone="success">La demande de congés a bien été envoyée.</Notice>
  </div>
);

export const RichContent = () => (
  <div style={col}>
    <Notice tone="warning" role="alert">
      <p className="font-semibold">Budget presque atteint</p>
      <p>Le service Marketing a consommé 92 % de son budget annuel.</p>
    </Notice>
  </div>
);

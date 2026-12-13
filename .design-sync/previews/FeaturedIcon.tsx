import { FeaturedIcon } from '@atelier/web';
import { CheckCircle, AlertTriangle, CreditCard01, Users01, Bell01 } from '@untitledui/icons';

const row = { display: 'flex', gap: 20, alignItems: 'center', flexWrap: 'wrap', padding: 12 } as const;

export const Colors = () => (
  <div style={row}>
    <FeaturedIcon icon={Bell01} color="brand" />
    <FeaturedIcon icon={Users01} color="gray" />
    <FeaturedIcon icon={CheckCircle} color="success" />
    <FeaturedIcon icon={AlertTriangle} color="warning" />
    <FeaturedIcon icon={CreditCard01} color="error" />
  </div>
);

export const Themes = () => (
  <div style={row}>
    <FeaturedIcon icon={CheckCircle} color="brand" theme="light" size="lg" />
    <FeaturedIcon icon={CheckCircle} color="brand" theme="gradient" size="lg" />
    <FeaturedIcon icon={CheckCircle} color="brand" theme="dark" size="lg" />
    <FeaturedIcon icon={CheckCircle} color="brand" theme="modern" size="lg" />
    <FeaturedIcon icon={CheckCircle} color="brand" theme="outline" size="lg" />
  </div>
);

export const Sizes = () => (
  <div style={row}>
    <FeaturedIcon icon={Bell01} color="brand" size="sm" />
    <FeaturedIcon icon={Bell01} color="brand" size="md" />
    <FeaturedIcon icon={Bell01} color="brand" size="lg" />
    <FeaturedIcon icon={Bell01} color="brand" size="xl" />
  </div>
);

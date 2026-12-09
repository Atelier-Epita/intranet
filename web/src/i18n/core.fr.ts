import fr from './locales/fr.json';
import ordersFr from './locales/orders.fr.json';
import publicFr from './locales/public.fr.json';
import recruitmentFr from './locales/recruitment.fr.json';
import siteFr from './locales/site.fr.json';
import uiFr from './locales/ui.fr.json';

/** Public-site strings, rendered on the server and shipped with the first page. */
export const coreFr = {
  ...fr,
  ...publicFr,
  orders: ordersFr,
  recruitment: recruitmentFr,
  site: siteFr,
  ui: uiFr,
};

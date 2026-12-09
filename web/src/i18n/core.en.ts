import en from './locales/en.json';
import ordersEn from './locales/orders.en.json';
import publicEn from './locales/public.en.json';
import recruitmentEn from './locales/recruitment.en.json';
import siteEn from './locales/site.en.json';
import uiEn from './locales/ui.en.json';

/** Public-site strings, rendered on the server and shipped with the first page. */
export const coreEn = {
  ...en,
  ...publicEn,
  orders: ordersEn,
  recruitment: recruitmentEn,
  site: siteEn,
  ui: uiEn,
};

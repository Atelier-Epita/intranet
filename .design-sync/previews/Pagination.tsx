import { Pagination } from '@atelier/web';

const noop = () => {};
const wrap = { maxWidth: 480 } as const;

export const Middle = () => (
  <div style={wrap}><Pagination hasPrevious hasNext page={2} onPrevious={noop} onNext={noop} /></div>
);
export const FirstPage = () => (
  <div style={wrap}><Pagination hasPrevious={false} hasNext page={1} onPrevious={noop} onNext={noop} /></div>
);
export const LastPage = () => (
  <div style={wrap}><Pagination hasPrevious hasNext={false} page={5} onPrevious={noop} onNext={noop} /></div>
);

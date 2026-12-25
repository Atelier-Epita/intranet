import { fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useSwipeDown } from './useSwipeDown';

function Sheet({ onClose, enabled }: { onClose: () => void; enabled?: boolean }) {
  const ref = useSwipeDown<HTMLDivElement>(onClose, enabled);
  return (
    <div ref={ref} data-testid="sheet">
      <div data-swipe-handle>Header</div>
      <div data-testid="body">
        <input aria-label="Name" />
        <p>Text</p>
      </div>
    </div>
  );
}

function swipe(target: Element, [x, y]: [number, number], release = true) {
  const touch = (clientX: number, clientY: number) => ({
    touches: [{ identifier: 1, target, clientX, clientY } as unknown as Touch],
  });
  fireEvent.touchStart(target, touch(100, 100));
  fireEvent.touchMove(target, touch(100 + x / 2, 100 + y / 2));
  fireEvent.touchMove(target, touch(100 + x, 100 + y));
  if (release) fireEvent.touchEnd(target, { touches: [] });
}

describe('useSwipeDown', () => {
  const width = window.innerWidth;
  beforeEach(() => {
    window.innerWidth = 390;
  });
  afterEach(() => {
    window.innerWidth = width;
  });

  it('follows the finger and closes on release', () => {
    const onClose = vi.fn();
    render(<Sheet onClose={onClose} />);
    swipe(screen.getByText('Text'), [5, 200], false);
    expect(screen.getByTestId('sheet').style.translate).toBe('0px 200px');
    expect(onClose).not.toHaveBeenCalled();
    fireEvent.touchEnd(screen.getByText('Text'), { touches: [] });
    expect(onClose).toHaveBeenCalledOnce();
  });

  it('ignores sideways and upward moves, scrolled content and larger screens', () => {
    const onClose = vi.fn();
    render(<Sheet onClose={onClose} />);
    const text = screen.getByText('Text');
    swipe(text, [200, 40]);
    swipe(text, [0, -200]);
    screen.getByTestId('body').scrollTop = 30;
    swipe(text, [0, 200]);
    screen.getByTestId('body').scrollTop = 0;
    window.innerWidth = 1200;
    swipe(text, [0, 200]);
    expect(onClose).not.toHaveBeenCalled();
  });

  it('only closes from the header once a text was typed', () => {
    const onClose = vi.fn();
    render(<Sheet onClose={onClose} />);
    fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Drill' } });
    swipe(screen.getByText('Text'), [0, 200]);
    expect(onClose).not.toHaveBeenCalled();
    swipe(screen.getByText('Header'), [0, 200]);
    expect(onClose).toHaveBeenCalledOnce();
  });

  it('does nothing when the window cannot be dismissed', () => {
    const onClose = vi.fn();
    render(<Sheet onClose={onClose} enabled={false} />);
    swipe(screen.getByText('Header'), [0, 200]);
    expect(onClose).not.toHaveBeenCalled();
  });
});

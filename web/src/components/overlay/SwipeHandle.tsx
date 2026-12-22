/** Bar at the top of a window on phones, showing that it can be swiped down. */
export function SwipeHandle() {
  return (
    <div
      data-swipe-handle
      aria-hidden="true"
      className="flex shrink-0 justify-center pt-2 pb-1 sm:hidden"
    >
      <span className="h-1 w-10 rounded-full bg-quaternary" />
    </div>
  );
}

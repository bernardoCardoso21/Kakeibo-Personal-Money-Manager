import { useEffect, useRef, type ReactNode, type RefObject } from 'react';

export function StepHeading({
  id,
  focusOnMount = true,
  ref,
  children,
}: {
  id: string;
  focusOnMount?: boolean;
  ref?: RefObject<HTMLHeadingElement | null>;
  children: ReactNode;
}) {
  const own = useRef<HTMLHeadingElement>(null);
  const heading = ref ?? own;
  const focus = useRef(focusOnMount);
  useEffect(() => {
    if (focus.current) heading.current?.focus();
  }, [heading]);
  return (
    <h2 ref={heading} id={id} tabIndex={-1} className="text-lg font-semibold">
      {children}
    </h2>
  );
}

import { useEffect, type ReactNode } from 'react';
import { X } from 'lucide-react';

export interface ModalProps {
  open: boolean;
  title: ReactNode;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
  /** Tailwind max-width class, defaults to max-w-lg */
  widthClass?: string;
}

export function Modal({ open, title, onClose, children, footer, widthClass = 'max-w-lg' }: ModalProps) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  if (!open) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true">
      <div className="absolute inset-0 bg-[#1E2421]/40 backdrop-blur-[2px]" onClick={onClose} />
      <div
        className={`relative flex max-h-[90vh] w-full ${widthClass} flex-col overflow-hidden rounded-3xl border border-[#E6DFD3] bg-white shadow-[0_24px_60px_-28px_rgba(30,36,33,0.45)]`}
      >
        <div className="flex items-center justify-between border-b border-[#EEE8DD] px-6 py-4">
          <h3 className="font-serif-editorial text-lg font-bold text-[#1E2421]">{title}</h3>
          <button
            type="button"
            onClick={onClose}
            aria-label="关闭"
            className="cursor-pointer rounded-full p-1.5 text-[#8C948F] transition hover:bg-[#F4EFE6] hover:text-[#1E2421]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto px-6 py-5">{children}</div>
        {footer && <div className="flex justify-end gap-2 border-t border-[#EEE8DD] px-6 py-4">{footer}</div>}
      </div>
    </div>
  );
}

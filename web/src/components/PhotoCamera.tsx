import { Dialog, Modal, ModalOverlay } from '@ui/application/modals/modal';
import { Button } from '@ui/base/buttons/button';
import { Camera01, ImagePlus, XClose } from '@untitledui/icons';
import { useRef, useState } from 'react';
import { Button as AriaButton, Heading as AriaHeading } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { captureFrame } from '../lib/camera';
import { useCamera } from '../lib/useCamera';
import { useSwipeDown } from '../lib/useSwipeDown';
import { FilePickButton } from './FilePickButton';

export interface PhotoCameraProps {
  /** Accessible name and visible title, "Prendre une photo" by default. */
  title?: string;
  /** Name of the file taken. */
  fileName?: string;
  /** Label of the file input offered when the camera cannot be used. */
  pickLabel: string;
  multiple?: boolean;
  /** Receives the photo taken, or the files chosen instead. */
  onFiles: (files: File[]) => void;
  onClose: () => void;
}

/**
 * Camera filling the whole screen, showing exactly what the photo will hold. When it is refused or
 * missing, asks again or takes a file instead.
 */
export function PhotoCamera({
  title,
  fileName,
  pickLabel,
  multiple,
  onFiles,
  onClose,
}: PhotoCameraProps) {
  const { t } = useTranslation();
  const videoRef = useRef<HTMLVideoElement>(null);
  const [attempt, setAttempt] = useState(0);
  const state = useCamera(videoRef, true, attempt);
  const swipe = useSwipeDown<HTMLDivElement>(onClose);
  const failed = state === 'denied' || state === 'unavailable';

  async function shoot() {
    const video = videoRef.current;
    if (!video) return;
    try {
      onFiles([await captureFrame(video, fileName)]);
    } catch {
      // Capture failed: the form keeps its file input.
    } finally {
      onClose();
    }
  }

  function onPicked(files: File[]) {
    onFiles(files);
    onClose();
  }

  return (
    <ModalOverlay
      isOpen
      onOpenChange={(open) => !open && onClose()}
      className="p-0 [--modal-pb:0px] [--modal-pt:0px] sm:p-0 sm:[--modal-pb:0px] sm:[--modal-pt:0px]"
    >
      <Modal ref={swipe} className="h-dvh max-h-none rounded-none bg-black sm:rounded-none">
        <Dialog className="h-full overflow-hidden text-white">
          <video
            ref={videoRef}
            className="absolute inset-0 size-full object-contain"
            hidden={failed}
            playsInline
            muted
            aria-label={t('camera.preview')}
          />
          <header className="absolute inset-x-0 top-0 flex items-center justify-between gap-4 bg-linear-to-b from-black/70 to-transparent pt-[max(0.75rem,env(safe-area-inset-top))] pr-[max(0.75rem,env(safe-area-inset-right))] pb-6 pl-[max(1rem,env(safe-area-inset-left))]">
            <AriaHeading slot="title" className="font-semibold text-lg text-white">
              {title ?? t('camera.open')}
            </AriaHeading>
            <AriaButton
              onPress={onClose}
              aria-label={t('camera.close')}
              className="flex size-12 shrink-0 cursor-pointer items-center justify-center rounded-full bg-black/60 pressed:bg-black text-white outline-white focus-visible:outline-3"
            >
              <XClose className="size-6" aria-hidden="true" />
            </AriaButton>
          </header>
          {state === 'starting' && (
            <p role="status" className="absolute inset-0 m-auto h-fit px-6 text-center text-md">
              {t('camera.starting')}
            </p>
          )}
          {failed ? (
            <div className="absolute inset-0 m-auto flex h-fit max-w-sm flex-col gap-3 px-6">
              <p role="alert" className="pb-3 text-center text-md">
                {t(`camera.${state}`)}
              </p>
              <Button size="lg" className="w-full" onPress={() => setAttempt(attempt + 1)}>
                {t('camera.retry')}
              </Button>
              <FilePickButton
                label={t('camera.open')}
                icon={Camera01}
                capture="environment"
                className="w-full *:w-full"
                onFiles={onPicked}
              />
              <FilePickButton
                label={pickLabel}
                icon={ImagePlus}
                multiple={multiple}
                className="w-full *:w-full"
                onFiles={onPicked}
              />
            </div>
          ) : (
            // Under the thumb: at the bottom, or on the right of a phone held sideways.
            <AriaButton
              isDisabled={state !== 'live'}
              onPress={shoot}
              aria-label={t('camera.shoot')}
              className="absolute inset-x-0 bottom-[max(1.5rem,env(safe-area-inset-bottom))] mx-auto size-20 pressed:scale-90 cursor-pointer rounded-full border-4 border-white bg-white bg-clip-content p-1 shadow-[0_0_0_2px_rgb(0_0_0/0.5)] outline-white transition-transform focus-visible:outline-3 focus-visible:outline-offset-4 disabled:cursor-default disabled:opacity-40 [@media(orientation:landscape)_and_(max-height:500px)]:inset-x-auto [@media(orientation:landscape)_and_(max-height:500px)]:inset-y-0 [@media(orientation:landscape)_and_(max-height:500px)]:right-[max(1.5rem,env(safe-area-inset-right))] [@media(orientation:landscape)_and_(max-height:500px)]:my-auto"
            />
          )}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}

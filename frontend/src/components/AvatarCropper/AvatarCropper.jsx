import { useState, useRef, useEffect, useCallback } from 'react';
import './AvatarCropper.css';

const CONTAINER = 320;
const OUTPUT = 512;
const MIN_ZOOM = 1;
const MAX_ZOOM = 4;

function clamp(v, min, max) {
  return Math.min(Math.max(v, min), max);
}

function AvatarCropper({ src, onCancel, onSave }) {
  const [img, setImg] = useState(null);
  const [zoom, setZoom] = useState(MIN_ZOOM);
  const [offset, setOffset] = useState({ x: 0, y: 0 });

  const dragRef = useRef({ active: false, startX: 0, startY: 0, baseX: 0, baseY: 0 });
  const containerRef = useRef(null);
  const zoomRef = useRef(MIN_ZOOM);

  useEffect(() => {
    const image = new Image();
    image.onload = () => {
      setImg(image);
      setZoom(MIN_ZOOM);
      zoomRef.current = MIN_ZOOM;
      setOffset({ x: 0, y: 0 });
    };
    image.onerror = () => onCancel();
    image.src = src;
  }, [src]);

  const base = img
    ? (() => {
        const scale = Math.max(CONTAINER / img.naturalWidth, CONTAINER / img.naturalHeight);
        return { w: img.naturalWidth * scale, h: img.naturalHeight * scale };
      })()
    : { w: CONTAINER, h: CONTAINER };

  const clampOffset = useCallback(
    (x, y, z) => {
      const maxX = Math.max(0, (base.w * z - CONTAINER) / 2);
      const maxY = Math.max(0, (base.h * z - CONTAINER) / 2);
      return { x: clamp(x, -maxX, maxX), y: clamp(y, -maxY, maxY) };
    },
    [base.w, base.h]
  );

  const applyZoom = (nextZoom, px = 0, py = 0) => {
    const z = clamp(nextZoom, MIN_ZOOM, MAX_ZOOM);
    const prevZ = zoomRef.current;
    const f = z / prevZ;
    
    zoomRef.current = z;
    setZoom(z);
    setOffset((prev) => clampOffset(px + (prev.x - px) * f, py + (prev.y - py) * f, z));
  };

  const handleWheel = (e) => {
    e.preventDefault();
    const rect = containerRef.current.getBoundingClientRect();
    const px = e.clientX - rect.left - CONTAINER / 2;
    const py = e.clientY - rect.top - CONTAINER / 2;
    const factor = e.deltaY < 0 ? 1.1 : 1 / 1.1;
    applyZoom(zoom * factor, px, py);
  };

  const handlePointerDown = (e) => {
    e.currentTarget.setPointerCapture(e.pointerId);
    dragRef.current = {
      active: true,
      startX: e.clientX,
      startY: e.clientY,
      baseX: offset.x,
      baseY: offset.y,
    };
  };

  const handlePointerMove = (e) => {
    if (!dragRef.current.active) return;
    const dx = e.clientX - dragRef.current.startX;
    const dy = e.clientY - dragRef.current.startY;
    setOffset(clampOffset(dragRef.current.baseX + dx, dragRef.current.baseY + dy, zoom));
  };

  const handlePointerUp = (e) => {
    dragRef.current.active = false;
    e.currentTarget.releasePointerCapture(e.pointerId);
  };

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onCancel();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onCancel]);

  const handleSave = () => {
    if (!img) return;

    const scaledW = base.w * zoom;
    const scaledH = base.h * zoom;
    const imgLeft = (CONTAINER - scaledW) / 2 + offset.x;
    const imgTop = (CONTAINER - scaledH) / 2 + offset.y;

    const srcX = (-imgLeft / scaledW) * img.naturalWidth;
    const srcY = (-imgTop / scaledH) * img.naturalHeight;
    const srcW = (CONTAINER / scaledW) * img.naturalWidth;
    const srcH = (CONTAINER / scaledH) * img.naturalHeight;

    const canvas = document.createElement('canvas');
    canvas.width = OUTPUT;
    canvas.height = OUTPUT;
    const ctx = canvas.getContext('2d');
    ctx.imageSmoothingQuality = 'high';
    ctx.drawImage(img, srcX, srcY, srcW, srcH, 0, 0, OUTPUT, OUTPUT);

    canvas.toBlob(
      (blob) => {
        if (!blob) return;
        const file = new File([blob], 'avatar.jpg', { type: 'image/jpeg' });
        onSave(file, URL.createObjectURL(blob));
      },
      'image/jpeg',
      0.92
    );
  };

  return (
    <div className="cropper-overlay" onClick={onCancel}>
      <div className="cropper-modal" onClick={(e) => e.stopPropagation()}>
        <h3 className="cropper-title">Выбрать фото</h3>

        <div
          ref={containerRef}
          className="cropper-area"
          style={{ width: CONTAINER, height: CONTAINER }}
          onWheel={handleWheel}
          onPointerDown={handlePointerDown}
          onPointerMove={handlePointerMove}
          onPointerUp={handlePointerUp}
          onPointerCancel={handlePointerUp}
        >
          {img && (
            <img
              src={src}
              alt=""
              className="cropper-img"
              draggable={false}
              style={{
                width: base.w,
                height: base.h,
                transform: `translate(calc(-50% + ${offset.x}px), calc(-50% + ${offset.y}px)) scale(${zoom})`,
              }}
            />
          )}
          
        </div>

        <div className="cropper-zoom">
          <span className="cropper-zoom-icon">−</span>
          <input
            type="range"
            min={MIN_ZOOM}
            max={MAX_ZOOM}
            step={0.01}
            value={zoom}
            onChange={(e) => applyZoom(parseFloat(e.target.value))}
            className="cropper-slider"
          />
          <span className="cropper-zoom-icon">+</span>
        </div>

        <p className="cropper-hint">Перетащите фото, чтобы изменить область · колесо мыши — масштаб</p>

        <div className="cropper-actions">
          <button type="button" className="cropper-btn cropper-btn--cancel" onClick={onCancel}>
            Отмена
          </button>
          <button type="button" className="cropper-btn cropper-btn--save" onClick={handleSave} disabled={!img}>
            Сохранить
          </button>
        </div>
      </div>
    </div>
  );
}

export default AvatarCropper;
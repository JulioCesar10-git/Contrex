// Funciones pequeñas que usan varias pantallas

export const $ = (c: number) =>
  (c / 100).toLocaleString("es-MX", { style: "currency", currency: "MXN" });

export const aCent = (s: string) => Math.round((parseFloat(s) || 0) * 100);

export const aPesos = (c: number) => (c / 100).toFixed(2);

export const msg = (e: unknown) =>
  e instanceof Error ? e.message : String((e as { message?: string })?.message ?? e);
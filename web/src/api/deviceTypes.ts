/** Types of the devices service (`services/devices/openapi.yaml`). */

export const DEVICE_KINDS = [
  'label_printer',
  'printer_3d',
  'cutter',
  'embroidery',
  'raspberry_pi',
  'other',
] as const;
export type DeviceKind = (typeof DEVICE_KINDS)[number];

export const DEVICE_STATUSES = ['online', 'offline', 'error', 'disabled'] as const;
export type DeviceStatus = (typeof DEVICE_STATUSES)[number];

export const JOB_TYPES = ['label', 'generic', 'manual'] as const;
export type JobType = (typeof JOB_TYPES)[number];

export const JOB_STATUSES = [
  'queued',
  'delivered',
  'running',
  'done',
  'failed',
  'cancelled',
] as const;
export type JobStatus = (typeof JOB_STATUSES)[number];

export const PRINT_STATUSES = [
  'in_progress',
  'completed',
  'cancelled',
  'error',
  'interrupted',
] as const;
export type PrintStatus = (typeof PRINT_STATUSES)[number];

export interface Moonraker {
  url?: string;
  enabled?: boolean;
  has_api_key?: boolean;
  filament_item_id?: string;
  grams_per_meter?: number;
  last_sync_at?: string;
  /** Error code: unreachable, unauthorized, invalid_answer. */
  last_error?: string;
}

export interface PrinterState {
  state?: string;
  filename?: string;
  /** 0 to 1. */
  progress?: number;
  extruder_temp?: number;
  extruder_target?: number;
  bed_temp?: number;
  bed_target?: number;
  updated_at?: string;
}

export interface Device {
  id: string;
  kind: DeviceKind;
  name: string;
  site_id: string;
  location_id?: string;
  model?: string;
  status: DeviceStatus;
  last_seen_at?: string;
  metadata?: Record<string, string>;
  key_prefix?: string;
  moonraker?: Moonraker;
  printer?: PrinterState;
  created_by?: string;
  created_at: string;
  updated_at?: string;
  version: number;
}

export interface DeviceInput {
  kind: DeviceKind;
  name: string;
  site_id: string;
  location_id?: string;
  model?: string;
}

export interface DevicePatch {
  name?: string;
  /** Empty string clears it. */
  location_id?: string;
  model?: string;
  disabled?: boolean;
  version?: number;
}

export interface MoonrakerInput {
  url: string;
  enabled: boolean;
  /** Omitted keeps the stored key; empty string clears it. */
  api_key?: string;
  filament_item_id?: string;
  grams_per_meter?: number;
}

/** A device and its new API key, shown once. */
export interface DeviceCredentials {
  device: Device;
  api_key: string;
}

export interface StockLine {
  item_id: string;
  quantity: number;
  unit?: string;
  reference: string;
  status: 'pending' | 'done' | 'failed';
  error?: string;
}

export interface Job {
  id: string;
  device_id?: string;
  site_id: string;
  type: JobType;
  status: JobStatus;
  payload?: Record<string, unknown>;
  project_id?: string;
  file_id?: string;
  notes?: string;
  consumables?: StockLine[];
  attempts?: number;
  error?: string;
  result?: Record<string, unknown>;
  created_by?: string;
  created_at: string;
  updated_at?: string;
  started_at?: string;
  finished_at?: string;
}

export interface JobInput {
  payload: Record<string, unknown>;
  project_id?: string;
}

export interface ConsumableInput {
  item_id: string;
  quantity: number;
}

export interface LogInput {
  project_id?: string;
  file_id?: string;
  notes?: string;
  started_at?: string;
  ended_at?: string;
  consumables?: ConsumableInput[];
}

export interface Print {
  id: string;
  device_id: string;
  site_id: string;
  moonraker_job_id: string;
  filename: string;
  status: PrintStatus;
  started_at?: string;
  ended_at?: string;
  print_duration_s?: number;
  filament_used_mm?: number;
  user_id?: string;
  project_id?: string;
  attributed_by?: string;
  attributed_at?: string;
  stock?: StockLine;
}

export interface AttributionInput {
  /** Empty clears it. */
  user_id?: string;
  /** Empty clears it. */
  project_id?: string;
  consume_filament?: boolean;
}

export interface DeviceFilters {
  site?: string;
  kind?: DeviceKind | '';
  status?: DeviceStatus | '';
}

export interface JobFilters {
  site?: string;
  device?: string;
  type?: JobType | '';
  /** Comma separated statuses. */
  status?: string;
}

export interface PrintFilters {
  status?: PrintStatus | '';
  unattributed?: boolean;
}

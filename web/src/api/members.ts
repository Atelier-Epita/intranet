import { download, enc, http, importCsv, listPage, request, type Signal } from './client';
import type {
  BulkInput,
  BulkResult,
  CreatedMember,
  DirectoryEntry,
  HistoryEntry,
  ImportReport,
  Mandate,
  MandateInput,
  Member,
  MemberFilters,
  MemberInput,
  MemberPatch,
  OnboardingInput,
  Status,
  StatusInput,
  Term,
  TrainingType,
  TrainingTypeInput,
  Validation,
} from './memberTypes';
import type { PageParams } from './types';

const BASE = '/v1/members';

export const listMembers = (filters: MemberFilters & PageParams, signal?: Signal) =>
  listPage<Member>(BASE, filters, signal);

/** Public cards of active members, readable by any member (search or IDs, max 100). */
export const listDirectory = (
  { ids, ...filters }: { q?: string; ids?: string[] } & PageParams,
  signal?: Signal,
) => listPage<DirectoryEntry>(`${BASE}/directory`, { ...filters, ids: ids?.join(',') }, signal);

export const getMember = (id: string, withPrivate = false, signal?: Signal) =>
  request<Member>(`${BASE}/${enc(id)}`, { query: { private: withPrivate || undefined }, signal });

export const getMyMember = (signal?: Signal) => http.get<Member>(`${BASE}/me`, signal);

export const completeOnboarding = (input: OnboardingInput) =>
  http.put<Member>(`${BASE}/me/onboarding`, input);

/** Asks a member to fill the onboarding form at their next visit. */
export const requestOnboarding = (id: string) => http.post<Member>(`${BASE}/${enc(id)}/onboarding`);

export const createMember = (input: MemberInput) => http.post<CreatedMember>(BASE, input);

export const updateMember = (id: string, patch: MemberPatch) =>
  http.patch<Member>(`${BASE}/${enc(id)}`, patch);

export const setMemberStatus = (id: string, status: string) =>
  http.put<Member>(`${BASE}/${enc(id)}/status`, { status });

/** Departure (soft delete) or, with `force`, immediate erasure. */
export const deleteMember = (id: string, force = false) =>
  http.delete<Member>(`${BASE}/${enc(id)}`, { force: force || undefined });

export const restoreMember = (id: string) => http.post<Member>(`${BASE}/${enc(id)}/restore`);

export const retryProvisioning = (id: string) =>
  http.post<CreatedMember>(`${BASE}/provisionings/${enc(id)}/retry`);

export const bulkMembers = (input: BulkInput) => http.post<BulkResult>(`${BASE}/bulk`, input);

export const exportMembersCsv = ({ q, status, pole, site }: MemberFilters) =>
  download(`${BASE}/export.csv`, 'members.csv', { query: { q, status, pole, site } });

/** Imports a CSV; validation failures (422) resolve with the per-line report. */
export const importMembersCsv = (file: File, dryRun: boolean) =>
  importCsv<ImportReport>(`${BASE}/import`, file, dryRun);

export const exportMyData = () => download(`${BASE}/me/export`, 'my-data.json');

export const listHistory = (id: string, page: PageParams, signal?: Signal) =>
  listPage<HistoryEntry>(`${BASE}/${enc(id)}/history`, page, signal);

export const listTerms = (id: string, page: PageParams, signal?: Signal) =>
  listPage<Term>(`${BASE}/${enc(id)}/terms`, page, signal);

export const listMandates = (id: string, page: PageParams, signal?: Signal) =>
  listPage<Mandate>(`${BASE}/${enc(id)}/mandates`, page, signal);

export const createMandate = (id: string, input: MandateInput) =>
  http.post<Mandate>(`${BASE}/${enc(id)}/mandates`, input);

export const deleteMandate = (id: string, mandateId: string) =>
  http.delete(`${BASE}/${enc(id)}/mandates/${enc(mandateId)}`);

export const listMemberTrainings = (id: string, page: PageParams, signal?: Signal) =>
  listPage<Validation>(`${BASE}/${enc(id)}/trainings`, page, signal);

export const validateTraining = (id: string, trainingId: string, validatedAt?: string) =>
  http.post<Validation>(`${BASE}/${enc(id)}/trainings`, {
    training_id: trainingId,
    validated_at: validatedAt,
  });

export const revokeTraining = (id: string, validationId: string) =>
  http.delete(`${BASE}/${enc(id)}/trainings/${enc(validationId)}`);

export const listStatuses = (page: PageParams = {}, signal?: Signal) =>
  listPage<Status>(`${BASE}/statuses`, page, signal);

export const createStatus = (input: StatusInput) => http.post<Status>(`${BASE}/statuses`, input);

export const updateStatus = (id: string, patch: Partial<StatusInput>) =>
  http.patch<Status>(`${BASE}/statuses/${enc(id)}`, patch);

export const deleteStatus = (id: string) => http.delete(`${BASE}/statuses/${enc(id)}`);

export const listTrainingTypes = (page: PageParams = {}, signal?: Signal) =>
  listPage<TrainingType>(`${BASE}/training-types`, page, signal);

export const createTrainingType = (input: TrainingTypeInput) =>
  http.post<TrainingType>(`${BASE}/training-types`, input);

export const updateTrainingType = (id: string, input: TrainingTypeInput) =>
  http.put<TrainingType>(`${BASE}/training-types/${enc(id)}`, input);

export const deleteTrainingType = (id: string) => http.delete(`${BASE}/training-types/${enc(id)}`);

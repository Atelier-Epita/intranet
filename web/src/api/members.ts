import { ApiError, type Download, download, pageQuery, request } from './client';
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
import type { Page, PageParams } from './types';

const BASE = '/v1/members';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

export function listMembers(
  filters: MemberFilters & PageParams,
  signal?: Signal,
): Promise<Page<Member>> {
  const { limit, cursor, ...rest } = filters;
  return request(BASE, { query: { ...rest, ...pageQuery({ limit, cursor }) }, signal });
}

/** Public cards of active members, readable by any member (search or IDs, max 100). */
export function listDirectory(
  filter: { q?: string; ids?: string[] } & PageParams,
  signal?: Signal,
): Promise<Page<DirectoryEntry>> {
  const { q, ids, ...page } = filter;
  return request(`${BASE}/directory`, {
    query: { q: q || undefined, ids: ids?.join(',') || undefined, ...pageQuery(page) },
    signal,
  });
}

export function getMember(id: string, withPrivate = false, signal?: Signal): Promise<Member> {
  return request(`${BASE}/${enc(id)}`, { query: { private: withPrivate || undefined }, signal });
}

export function getMyMember(signal?: Signal): Promise<Member> {
  return request(`${BASE}/me`, { signal });
}

export function completeOnboarding(input: OnboardingInput): Promise<Member> {
  return request(`${BASE}/me/onboarding`, { method: 'PUT', body: input });
}

/** Asks a member to fill the onboarding form at their next visit. */
export function requestOnboarding(id: string): Promise<Member> {
  return request(`${BASE}/${enc(id)}/onboarding`, { method: 'POST' });
}

export function createMember(input: MemberInput): Promise<CreatedMember> {
  return request(BASE, { method: 'POST', body: input });
}

export function updateMember(id: string, patch: MemberPatch): Promise<Member> {
  return request(`${BASE}/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function setMemberStatus(id: string, status: string): Promise<Member> {
  return request(`${BASE}/${enc(id)}/status`, { method: 'PUT', body: { status } });
}

/** Departure (soft delete) or, with `force`, immediate erasure. */
export function deleteMember(id: string, force = false): Promise<Member> {
  return request(`${BASE}/${enc(id)}`, { method: 'DELETE', query: { force: force || undefined } });
}

export function restoreMember(id: string): Promise<Member> {
  return request(`${BASE}/${enc(id)}/restore`, { method: 'POST' });
}

export function retryProvisioning(id: string): Promise<CreatedMember> {
  return request(`${BASE}/provisionings/${enc(id)}/retry`, { method: 'POST' });
}

export function bulkMembers(input: BulkInput): Promise<BulkResult> {
  return request(`${BASE}/bulk`, { method: 'POST', body: input });
}

export function exportMembersCsv(filters: MemberFilters): Promise<Download> {
  const { q, status, pole, site } = filters;
  return download(`${BASE}/export.csv`, 'members.csv', { query: { q, status, pole, site } });
}

/** Imports a CSV; validation failures (422) resolve with the per-line report. */
export async function importMembersCsv(file: File, dryRun: boolean): Promise<ImportReport> {
  const body = new FormData();
  body.append('file', file);
  try {
    return await request(`${BASE}/import`, {
      method: 'POST',
      query: { dry_run: dryRun || undefined },
      body,
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 422 && 'valid' in err.problem) {
      return err.problem as unknown as ImportReport;
    }
    throw err;
  }
}

export function exportMyData(): Promise<Download> {
  return download(`${BASE}/me/export`, 'my-data.json');
}

export function listHistory(id: string, page: PageParams, signal?: Signal) {
  return request<Page<HistoryEntry>>(`${BASE}/${enc(id)}/history`, {
    query: pageQuery(page),
    signal,
  });
}

export function listTerms(id: string, page: PageParams, signal?: Signal) {
  return request<Page<Term>>(`${BASE}/${enc(id)}/terms`, { query: pageQuery(page), signal });
}

export function listMandates(id: string, page: PageParams, signal?: Signal) {
  return request<Page<Mandate>>(`${BASE}/${enc(id)}/mandates`, { query: pageQuery(page), signal });
}

export function createMandate(id: string, input: MandateInput): Promise<Mandate> {
  return request(`${BASE}/${enc(id)}/mandates`, { method: 'POST', body: input });
}

export function deleteMandate(id: string, mandateId: string): Promise<void> {
  return request(`${BASE}/${enc(id)}/mandates/${enc(mandateId)}`, { method: 'DELETE' });
}

export function listMemberTrainings(id: string, page: PageParams, signal?: Signal) {
  return request<Page<Validation>>(`${BASE}/${enc(id)}/trainings`, {
    query: pageQuery(page),
    signal,
  });
}

export function validateTraining(
  id: string,
  trainingId: string,
  validatedAt?: string,
): Promise<Validation> {
  return request(`${BASE}/${enc(id)}/trainings`, {
    method: 'POST',
    body: { training_id: trainingId, validated_at: validatedAt },
  });
}

export function revokeTraining(id: string, validationId: string): Promise<void> {
  return request(`${BASE}/${enc(id)}/trainings/${enc(validationId)}`, { method: 'DELETE' });
}

export function listStatuses(page: PageParams = {}, signal?: Signal) {
  return request<Page<Status>>(`${BASE}/statuses`, { query: pageQuery(page), signal });
}

export function createStatus(input: StatusInput): Promise<Status> {
  return request(`${BASE}/statuses`, { method: 'POST', body: input });
}

export function updateStatus(id: string, patch: Partial<StatusInput>): Promise<Status> {
  return request(`${BASE}/statuses/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deleteStatus(id: string): Promise<void> {
  return request(`${BASE}/statuses/${enc(id)}`, { method: 'DELETE' });
}

export function listTrainingTypes(page: PageParams = {}, signal?: Signal) {
  return request<Page<TrainingType>>(`${BASE}/training-types`, {
    query: pageQuery(page),
    signal,
  });
}

export function createTrainingType(input: TrainingTypeInput): Promise<TrainingType> {
  return request(`${BASE}/training-types`, { method: 'POST', body: input });
}

export function updateTrainingType(id: string, input: TrainingTypeInput): Promise<TrainingType> {
  return request(`${BASE}/training-types/${enc(id)}`, { method: 'PUT', body: input });
}

export function deleteTrainingType(id: string): Promise<void> {
  return request(`${BASE}/training-types/${enc(id)}`, { method: 'DELETE' });
}

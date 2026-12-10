import {apiRequest} from './client'
import type {AnalyticsData, AnalyticsSection} from '../../shared/types/analytics'

/**
 * GET /api/analytics/activity
 * GET /api/analytics/technology-popularity
 * GET /api/analytics/resolved-questions
 * GET /api/analytics/topic-mix
 * GET /api/analytics/intent
 * GET /api/analytics/tone
 * GET /api/analytics/error-resolution
 * GET /api/analytics/tag-catalog
 * GET /api/analytics/yearly-tags
 * GET /api/analytics/year-ledger
 * GET /api/analytics/resolved-by-year
 */
const SECTION_PATH: Record<AnalyticsSection, string> = {
    activity: 'activity',
    technologyPopularity: 'technology-popularity',
    resolvedQuestions: 'resolved-questions',
    topicMix: 'topic-mix',
    intent: 'intent',
    tone: 'tone',
    errorResolution: 'error-resolution',
    tagCatalog: 'tag-catalog',
    yearlyTags: 'yearly-tags',
    yearLedger: 'year-ledger',
    resolvedByYear: 'resolved-by-year',
}

export function getAnalyticsPath(section: AnalyticsSection): string {
    return `/analytics/${SECTION_PATH[section]}`
}

export function getAnalytics<TSection extends AnalyticsSection>(
    section: TSection,
    options?: {signal?: AbortSignal},
): Promise<AnalyticsData[TSection]> {
    return apiRequest<AnalyticsData[TSection]>(getAnalyticsPath(section), {
        method: 'GET',
        signal: options?.signal,
    })
}

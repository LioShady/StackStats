export interface ActivityDataPoint {
    period: string
    users: number
}

export interface TechnologyPopularityDataPoint {
    period: string
    technology: string
    count: number
}

export interface ResolvedQuestionsDataPoint {
    technology: string
    percentage: number
}

export interface TopicMixDataPoint {
    topic: string
    tag: string
    count: number
}

export interface CountDataPoint {
    label: string
    count: number
}

export interface ShareDataPoint {
    label: string
    percentage: number
}

export interface TagCatalogPoint {
    tag: string
    questions: number
    accepted: number
}

export interface YearlyTagPoint {
    period: string
    rank: number
    tag: string
    questions: number
    accepted: number
}

export interface YearLedgerPoint {
    period: string
    authors: number
    mentions: number
    tags: number
    leadingTag: string
    leadingQuestions: number
}

export interface ResolvedByYearPoint {
    period: string
    questions: number
    percentage: number
}

export interface AnalyticsData {
    activity: ActivityDataPoint[]
    technologyPopularity: TechnologyPopularityDataPoint[]
    resolvedQuestions: ResolvedQuestionsDataPoint[]
    topicMix: TopicMixDataPoint[]
    intent: CountDataPoint[]
    tone: CountDataPoint[]
    errorResolution: ShareDataPoint[]
    tagCatalog: TagCatalogPoint[]
    yearlyTags: YearlyTagPoint[]
    yearLedger: YearLedgerPoint[]
    resolvedByYear: ResolvedByYearPoint[]
}

export type AnalyticsSection = keyof AnalyticsData

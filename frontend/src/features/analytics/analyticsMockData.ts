import type {AnalyticsData} from '../../shared/types/analytics'

export const analyticsMockData: AnalyticsData = {
    "activity": [
        {"period": "2019", "users": 1250000},
        {"period": "2020", "users": 1480000},
        {"period": "2021", "users": 1710000},
        {"period": "2022", "users": 1650000},
        {"period": "2023", "users": 1420000},
        {"period": "2024", "users": 1180000},
        {"period": "2025", "users": 970000}
    ],
    "technologyPopularity": [
        {"period": "2019", "technology": "JavaScript", "count": 820000},
        {"period": "2019", "technology": "Python", "count": 610000},
        {"period": "2019", "technology": "Java", "count": 480000},
        {"period": "2019", "technology": "C#", "count": 390000},

        {"period": "2020", "technology": "JavaScript", "count": 850000},
        {"period": "2020", "technology": "Python", "count": 720000},
        {"period": "2020", "technology": "Java", "count": 500000},
        {"period": "2020", "technology": "C#", "count": 410000},

        {"period": "2021", "technology": "JavaScript", "count": 880000},
        {"period": "2021", "technology": "Python", "count": 840000},
        {"period": "2021", "technology": "Java", "count": 510000},
        {"period": "2021", "technology": "C#", "count": 430000},

        {"period": "2022", "technology": "JavaScript", "count": 860000},
        {"period": "2022", "technology": "Python", "count": 930000},
        {"period": "2022", "technology": "Java", "count": 520000},
        {"period": "2022", "technology": "C#", "count": 440000},

        {"period": "2023", "technology": "JavaScript", "count": 790000},
        {"period": "2023", "technology": "Python", "count": 1010000},
        {"period": "2023", "technology": "Java", "count": 500000},
        {"period": "2023", "technology": "C#", "count": 420000},

        {"period": "2024", "technology": "JavaScript", "count": 720000},
        {"period": "2024", "technology": "Python", "count": 1090000},
        {"period": "2024", "technology": "Java", "count": 470000},
        {"period": "2024", "technology": "C#", "count": 400000}
    ],
    "resolvedQuestions": [
        {"technology": "Java", "percentage": 78.4},
        {"technology": "C#", "percentage": 75.8},
        {"technology": "Python", "percentage": 72.6},
        {"technology": "JavaScript", "percentage": 68.9},
        {"technology": "PHP", "percentage": 64.3},
        {"technology": "C++", "percentage": 61.7}
    ],
    "topicMix": [
        {"topic": "linked lists", "tag": "c", "count": 18},
        {"topic": "async io", "tag": "python", "count": 11}
    ],
    "intent": [
        {"label": "bug", "count": 220},
        {"label": "how-to", "count": 140}
    ],
    "tone": [
        {"label": "neutral", "count": 310},
        {"label": "frustrated", "count": 48}
    ],
    "errorResolution": [
        {"label": "With an error", "percentage": 71.2},
        {"label": "Without an error", "percentage": 44.8}
    ],
    "tagCatalog": [
        {"tag": "javascript", "questions": 2100000, "accepted": 58.4},
        {"tag": "python", "questions": 1900000, "accepted": 62.1},
        {"tag": "java", "questions": 1600000, "accepted": 55.7}
    ],
    "yearlyTags": [
        {"period": "2020", "rank": 1, "tag": "javascript", "questions": 180000, "accepted": 57.2},
        {"period": "2020", "rank": 2, "tag": "python", "questions": 150000, "accepted": 61.4},
        {"period": "2021", "rank": 1, "tag": "python", "questions": 210000, "accepted": 63.0},
        {"period": "2021", "rank": 2, "tag": "javascript", "questions": 190000, "accepted": 56.8}
    ],
    "yearLedger": [
        {"period": "2020", "authors": 1480000, "mentions": 4200000, "tags": 18500, "leadingTag": "javascript", "leadingQuestions": 180000},
        {"period": "2021", "authors": 1710000, "mentions": 4600000, "tags": 19200, "leadingTag": "python", "leadingQuestions": 210000}
    ],
    "resolvedByYear": [
        {"period": "2020", "questions": 4200000, "percentage": 61.4},
        {"period": "2021", "questions": 4600000, "percentage": 58.9}
    ],
}

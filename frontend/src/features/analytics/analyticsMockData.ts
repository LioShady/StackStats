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
}

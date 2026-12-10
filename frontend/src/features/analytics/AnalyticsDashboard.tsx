import {Fragment, useState} from 'react'
import type {AnalyticsSection} from '../../shared/types/analytics'
import {useAnalytics} from './useAnalytics'

const sections: Array<{ id: AnalyticsSection; label: string; group?: string }> = [
    {id: 'activity', label: 'Question authors'},
    {id: 'technologyPopularity', label: 'Technology popularity'},
    {id: 'resolvedQuestions', label: 'Resolved questions'},
    {id: 'topicMix', label: 'Inferred topics'},
    {id: 'intent', label: 'Question intent'},
    {id: 'tone', label: 'Wording'},
    {id: 'errorResolution', label: 'Errors and answers'},
    {id: 'tagCatalog', label: 'Tag catalog', group: 'Tables'},
    {id: 'yearlyTags', label: 'Tags by year', group: 'Tables'},
    {id: 'yearLedger', label: 'Year ledger', group: 'Tables'},
    {id: 'resolvedByYear', label: 'Resolved by year', group: 'Tables'},
]

const seriesColors = ['#5b6cf9', '#13a88a', '#f59e43', '#e56888', '#8b5cf6', '#20a6c7']

const compactNumber = new Intl.NumberFormat('ru-RU', {
    notation: 'compact',
    maximumFractionDigits: 1,
})

const wholeNumber = new Intl.NumberFormat('ru-RU')

function percent(value: number) {
    return `${value.toLocaleString('ru-RU', {maximumFractionDigits: 1})}%`
}

interface Series {
    name: string
    color: string
    values: number[]
}

function LineChart({
                       periods,
                       series,
                       showArea = false,
                       yearChange = false,
                   }: {
    periods: string[]
    series: Series[]
    showArea?: boolean
    yearChange?: boolean
}) {
    const [hover, setHover] = useState<number | null>(null)
    const width = 820
    const height = 340
    const margin = {top: 24, right: 24, bottom: 44, left: 68}
    const plotWidth = width - margin.left - margin.right
    const plotHeight = height - margin.top - margin.bottom
    const maxValue = Math.max(...series.flatMap((item) => item.values), 0)
    const rawStep = maxValue > 0 ? maxValue / 4 : 1
    const stepMagnitude = 10 ** Math.floor(Math.log10(rawStep))
    const normalizedStep = rawStep / stepMagnitude
    const stepSize = (normalizedStep <= 1 ? 1 : normalizedStep <= 2 ? 2 : normalizedStep <= 5 ? 5 : 10) *
        stepMagnitude
    const axisMax = Math.max(stepSize * 4, 1)
    const yFor = (value: number) => margin.top + plotHeight * (1 - value / axisMax)
    const xFor = (index: number) =>
        margin.left + (periods.length < 2 ? plotWidth / 2 : (index / (periods.length - 1)) * plotWidth)
    const ticks = Array.from({length: 5}, (_, index) => (axisMax * index) / 4)

    if (!periods.length || !series.length) {
        return <div className="empty-chart">Insufficient data to generate a chart</div>
    }

    const hovered = yearChange && hover !== null ? series[0] : null
    const hoveredValue = hovered?.values[hover ?? 0]
    const previousValue = hover !== null && hover > 0 ? hovered?.values[hover - 1] : undefined
    const change = hoveredValue !== undefined && previousValue
        ? ((hoveredValue - previousValue) / previousValue) * 100
        : null
    const hoverX = hover === null ? 0 : xFor(hover)
    const hoverY = hoveredValue === undefined ? 0 : yFor(hoveredValue)
    const tooltipShift = hoverX / width < 0.14 ? '0' : hoverX / width > 0.86 ? '-100%' : '-50%'
    const tooltipAbove = hoverY > 78

    return (
        <div className="line-chart-wrap">
            <div className="line-chart-plot">
            <svg
                className="line-chart"
                viewBox={`0 0 ${width} ${height}`}
                role="img"
                aria-label="Trends in indicators over the years"
            >
                {showArea && (
                    <defs>
                        <linearGradient id="activity-area" x1="0" x2="0" y1="0" y2="1">
                            <stop offset="0%" stopColor={series[0].color} stopOpacity=".22"/>
                            <stop offset="100%" stopColor={series[0].color} stopOpacity="0"/>
                        </linearGradient>
                    </defs>
                )}
                {ticks.map((tick) => (
                    <g key={tick}>
                        <line
                            className="chart-grid-line"
                            x1={margin.left}
                            x2={width - margin.right}
                            y1={yFor(tick)}
                            y2={yFor(tick)}
                        />
                        <text className="chart-axis-label" x={margin.left - 12} y={yFor(tick) + 4} textAnchor="end">
                            {compactNumber.format(tick)}
                        </text>
                    </g>
                ))}
                {periods.map((period, index) => (
                    <g key={period}>
                        <line
                            className="chart-grid-line chart-grid-line-vertical"
                            x1={xFor(index)}
                            x2={xFor(index)}
                            y1={margin.top}
                            y2={margin.top + plotHeight}
                        />
                        <text className="chart-axis-label" x={xFor(index)} y={height - 13} textAnchor="middle">
                            {period}
                        </text>
                    </g>
                ))}
                {series.map((item, seriesIndex) => {
                    const points = item.values.map((value, index) => `${xFor(index)},${yFor(value)}`)
                    const path = points.map((point, index) => `${index === 0 ? 'M' : 'L'} ${point}`).join(' ')
                    const areaPath = `${path} L ${xFor(item.values.length - 1)},${margin.top + plotHeight} L ${xFor(0)},${margin.top + plotHeight} Z`

                    return (
                        <g key={item.name}>
                            {showArea && seriesIndex === 0 && (
                                <path d={areaPath} fill="url(#activity-area)"/>
                            )}
                            <path className="chart-series-line" d={path} stroke={item.color}/>
                            {item.values.map((value, index) => (
                                <g
                                    key={`${item.name}-${periods[index]}`}
                                    onMouseEnter={() => yearChange && setHover(index)}
                                    onMouseLeave={() => yearChange && setHover(null)}
                                >
                                    {yearChange && (
                                        <circle cx={xFor(index)} cy={yFor(value)} r="14" fill="transparent"/>
                                    )}
                                    <circle
                                        className="chart-point"
                                        cx={xFor(index)}
                                        cy={yFor(value)}
                                        r={yearChange && hover === index ? 6 : 4.5}
                                        fill={item.color}
                                    >
                                        {yearChange ? null : (
                                            <title>{`${item.name}: ${compactNumber.format(value)} · ${periods[index]}`}</title>
                                        )}
                                    </circle>
                                </g>
                            ))}
                        </g>
                    )
                })}
            </svg>
            {hovered && hover !== null && hoveredValue !== undefined && (
                <div
                    className={`chart-tooltip ${tooltipAbove ? '' : 'is-below'}`}
                    style={{
                        left: `${(hoverX / width) * 100}%`,
                        top: `${(hoverY / height) * 100}%`,
                        transform: tooltipAbove
                            ? `translate(${tooltipShift}, calc(-100% - 12px))`
                            : `translate(${tooltipShift}, 12px)`,
                    }}
                >
                    <div className="chart-tooltip-year">{periods[hover]}</div>
                    <div className="chart-tooltip-value">{wholeNumber.format(hoveredValue)} authors</div>
                    {change !== null && (
                        <div className="chart-tooltip-change">
                            {`${change > 0 ? '+' : ''}${change.toLocaleString('ru-RU', {maximumFractionDigits: 1})}% from ${periods[hover - 1]}`}
                        </div>
                    )}
                </div>
            )}
            </div>
            <div className="chart-legend" role="list" aria-label="Legend">
                {series.map((item) => (
                    <span className="legend-item" key={item.name} role="listitem">
                        <span className="legend-dot" style={{backgroundColor: item.color}}/>
                        {item.name}
                    </span>
                ))}
            </div>
        </div>
    )
}

interface AnalyticsDashboardProps {
    activeSection: AnalyticsSection
    onSectionChange: (section: AnalyticsSection) => void
}

export function AnalyticsDashboard({
                                       activeSection,
                                       onSectionChange,
                                   }: AnalyticsDashboardProps) {
    const {data, isLoading, error} = useAnalytics(activeSection)
    const chartConfig = {
        activity: {
            title: 'Question authors',
            description: 'Distinct authors of questions by year',
            insight: 'Most authors in one year',
        },
        technologyPopularity: {
            title: 'Technology popularity',
            description: 'Number of technology mentions by year',
            insight: 'Most popular technology in the latest period',
        },
        resolvedQuestions: {
            title: 'Resolved questions',
            description: 'Share of resolved questions by technology',
            insight: 'Average',
        },
        topicMix: {
            title: 'Inferred topics',
            description: 'Topics inferred for a sample of questions, beside the tag each question already had',
            insight: 'Most common topic',
        },
        intent: {
            title: 'Question intent',
            description: 'Why the question was asked, on the labeled sample',
            insight: 'Most common reason',
        },
        tone: {
            title: 'Wording',
            description: 'Tone of the question text. This describes the wording, not the person',
            insight: 'Most common tone',
        },
        errorResolution: {
            title: 'Errors and answers',
            description: 'Share of accepted answers when the question contains a concrete error',
            insight: 'Resolved, with an error',
        },
        tagCatalog: {
            title: 'Tag catalog',
            description: 'Forty tags with the most questions. A question that carries several tags is counted once for each of them',
            insight: 'Most used tag',
        },
        yearlyTags: {
            title: 'Tags by year',
            description: 'The five tags with the most questions in each year',
            insight: 'Years in the dump',
        },
        yearLedger: {
            title: 'Year ledger',
            description: 'Distinct question authors, tag mentions, and the leading tag. Mentions count every tag on a question, so they are higher than the number of questions',
            insight: 'Leading tag in the latest year',
        },
        resolvedByYear: {
            title: 'Resolved by year',
            description: 'Share of questions with an accepted answer, by year. A question with several tags is counted once for each of them',
            insight: 'Resolved in the latest year',
        },
    }[activeSection]

    const chartContent = () => {
        if (!data) return null

        if (activeSection === 'activity') {
            const points = data.filter((point): point is typeof point & { period: string; users: number } =>
                'users' in point,
            )
            const values = points.map((point) => point.users)
            const peakIndex = values.reduce((best, value, index) => (value > values[best] ? index : best), 0)

            return {
                type: 'line' as const,
                series: [{name: 'Question authors', color: seriesColors[0], values}],
                periods: points.map((point) => point.period),
                primaryMetric: wholeNumber.format(values[peakIndex] ?? 0),
                secondaryMetric: points[peakIndex] ? `In ${points[peakIndex].period}` : '',
                showArea: true,
                yearChange: true,
            }
        }

        if (activeSection === 'technologyPopularity') {
            const points = data.filter((point): point is typeof point & {
                period: string
                technology: string
                count: number
            } => 'period' in point && 'count' in point)
            const periods = [...new Set(points.map((point) => point.period))].sort()
            const technologies = [...new Set(points.map((point) => point.technology))]
            const series = technologies.map((technology, index) => ({
                name: technology,
                color: seriesColors[index % seriesColors.length],
                values: periods.map((period) =>
                    points.find((point) => point.period === period && point.technology === technology)?.count ?? 0,
                ),
            }))
            const latestIndex = periods.length - 1
            const leader = [...series].sort((a, b) => (b.values[latestIndex] ?? 0) - (a.values[latestIndex] ?? 0))[0]

            return {
                type: 'line' as const,
                series,
                periods,
                primaryMetric: leader?.name ?? '—',
                secondaryMetric: periods.length ? `By ${periods[latestIndex]} year` : '',
                showArea: false,
            }
        }

        if (activeSection === 'topicMix') {
            const points = data
                .filter((point): point is typeof point & { topic: string; tag: string; count: number } =>
                    'topic' in point && 'tag' in point,
                )
                .sort((a, b) => b.count - a.count)
            const leader = points[0]
            const maxCount = leader?.count ?? 0

            return {
                type: 'topics' as const,
                topics: points,
                maxCount,
                primaryMetric: leader?.topic ?? '—',
                secondaryMetric: leader ? `beside ${leader.tag}` : 'Sample is empty',
            }
        }

        if (activeSection === 'intent' || activeSection === 'tone') {
            const points = data
                .filter((point): point is typeof point & { label: string; count: number } =>
                    'label' in point && 'count' in point,
                )
                .sort((a, b) => b.count - a.count)
            const leader = points[0]
            return {
                type: 'topics' as const,
                topics: points.map((point) => ({topic: point.label, tag: '', count: point.count})),
                maxCount: leader?.count ?? 0,
                primaryMetric: leader?.label ?? '—',
                secondaryMetric: leader ? `${leader.count.toLocaleString('ru-RU')} questions` : 'Sample is empty',
            }
        }

        if (activeSection === 'tagCatalog') {
            const points = data.filter((point): point is typeof point & {
                tag: string
                questions: number
                accepted: number
            } => 'tag' in point && 'questions' in point && 'accepted' in point && !('period' in point))
            const leader = points[0]
            return {
                type: 'table' as const,
                headers: ['', 'Tag', 'Questions', 'Accepted'],
                align: ['right', 'left', 'right', 'right'] as const,
                rows: points.map((point, index) => [
                    String(index + 1).padStart(2, '0'),
                    point.tag,
                    wholeNumber.format(point.questions),
                    percent(point.accepted),
                ]),
                primaryMetric: leader?.tag ?? '—',
                secondaryMetric: leader ? `${wholeNumber.format(leader.questions)} questions` : 'No tags yet',
            }
        }

        if (activeSection === 'yearlyTags') {
            const points = data.filter((point): point is typeof point & {
                period: string
                rank: number
                tag: string
                questions: number
                accepted: number
            } => 'period' in point && 'rank' in point && 'tag' in point)
            const years = new Set(points.map((point) => point.period))
            let previous = ''
            return {
                type: 'table' as const,
                headers: ['Year', 'Rank', 'Tag', 'Questions', 'Accepted'],
                align: ['left', 'right', 'left', 'right', 'right'] as const,
                rows: points.map((point) => {
                    const year = point.period === previous ? '' : point.period
                    previous = point.period
                    return [
                        year,
                        String(point.rank),
                        point.tag,
                        wholeNumber.format(point.questions),
                        percent(point.accepted),
                    ]
                }),
                primaryMetric: years.size ? String(years.size) : '—',
                secondaryMetric: 'Five tags in each year',
            }
        }

        if (activeSection === 'yearLedger') {
            const points = data.filter((point): point is typeof point & {
                period: string
                authors: number
                mentions: number
                tags: number
                leadingTag: string
                leadingQuestions: number
            } => 'mentions' in point && 'leadingTag' in point)
            const latest = points[points.length - 1]
            return {
                type: 'table' as const,
                headers: ['Year', 'Authors', 'Tag mentions', 'Distinct tags', 'Leading tag', 'Its questions'],
                align: ['left', 'right', 'right', 'right', 'left', 'right'] as const,
                rows: points.map((point) => [
                    point.period,
                    wholeNumber.format(point.authors),
                    wholeNumber.format(point.mentions),
                    wholeNumber.format(point.tags),
                    point.leadingTag,
                    wholeNumber.format(point.leadingQuestions),
                ]),
                primaryMetric: latest?.leadingTag || '—',
                secondaryMetric: latest ? `In ${latest.period}` : 'No years yet',
            }
        }

        if (activeSection === 'resolvedByYear') {
            const points = data.filter((point): point is typeof point & {
                period: string
                questions: number
                percentage: number
            } => 'period' in point && 'questions' in point && 'percentage' in point && !('rank' in point))
            const latest = points[points.length - 1]
            return {
                type: 'table' as const,
                headers: ['Year', 'Questions', 'Resolved'],
                align: ['left', 'right', 'right'] as const,
                rows: points.map((point) => [
                    point.period,
                    wholeNumber.format(point.questions),
                    percent(point.percentage),
                ]),
                primaryMetric: latest ? percent(latest.percentage) : '—',
                secondaryMetric: latest ? `In ${latest.period}` : 'No years yet',
            }
        }

        if (activeSection === 'errorResolution') {
            const points = data
                .filter((point): point is typeof point & { label: string; percentage: number } =>
                    'label' in point && 'percentage' in point,
                )
                .sort((a, b) => b.percentage - a.percentage)
            const withError = points.find((point) => point.label === 'With an error')
            return {
                type: 'bars' as const,
                resolved: points.map((point) => ({technology: point.label, percentage: point.percentage})),
                primaryMetric: withError
                    ? `${withError.percentage.toLocaleString('ru-RU', {maximumFractionDigits: 1})}%`
                    : '—',
                secondaryMetric: 'Accepted answers in the sample',
            }
        }

        const points = data
            .filter((point): point is typeof point & { technology: string; percentage: number } =>
                'percentage' in point,
            )
            .sort((a, b) => b.percentage - a.percentage)
        const average = points.length
            ? points.reduce((sum, point) => sum + point.percentage, 0) / points.length
            : 0

        return {
            type: 'bars' as const,
            resolved: points,
            primaryMetric: `${average.toLocaleString('ru-RU', {maximumFractionDigits: 1})}%`,
            secondaryMetric: `${points.length} technologies`,
        }
    }

    const chart = chartContent()

    return (
        <div className="app-shell">
            <aside className="sidebar">
                <nav className="navigation" aria-label="Analytics sections">
                    {sections.map((section, index) => {
                        const showGroup = section.group && sections[index - 1]?.group !== section.group
                        return (
                            <Fragment key={section.id}>
                                {showGroup ? <div className="nav-group">{section.group}</div> : null}
                                <button
                                    className={`navigation-button ${activeSection === section.id ? 'is-active' : ''}`}
                                    type="button"
                                    aria-pressed={activeSection === section.id}
                                    onClick={() => onSectionChange(section.id)}
                                >
                                    <span className={`nav-icon nav-icon-${index + 1}`} aria-hidden="true"/>
                                    <span>{section.label}</span>
                                </button>
                            </Fragment>
                        )
                    })}
                </nav>
                <div className="sidebar-footer">
                    2026
                </div>
            </aside>

            <main className="content">
                <section className="dashboard">
                    <header className="dashboard-header">
                        <h1 className="dashboard-title">
                            {sections.find((section) => section.id === activeSection)?.label}
                        </h1>
                    </header>

                    {isLoading && <div className="status">Loading data…</div>}
                    {error && !isLoading && (
                        <div className="status is-error">Failed to load data: {error}</div>
                    )}
                    {!isLoading && data && chart && (
                        <>
                            {activeSection !== 'yearlyTags' && (
                                <div className="metric-card">
                                    <div className="metric-label">{chartConfig.insight}</div>
                                    <div className="metric-value">{chart.primaryMetric}</div>
                                    <div className="metric-note">{chart.secondaryMetric}</div>
                                </div>
                            )}

                            <section className="chart-card" aria-labelledby="chart-title">
                                <header className="chart-card-header">
                                    <h2 className="chart-title" id="chart-title">{chartConfig.title}</h2>
                                    <p className="chart-description">{chartConfig.description}</p>
                                </header>
                                {chart.type === 'table' ? (
                                    chart.rows.length === 0 ? (
                                        <div className="empty-chart">Insufficient data to generate a chart</div>
                                    ) : (
                                        <div className="table-wrap">
                                            <table className="data-table">
                                                <thead>
                                                <tr>
                                                    {chart.headers.map((header, index) => (
                                                        <th className={chart.align[index] === 'right' ? 'num' : undefined} key={header || index}>
                                                            {header}
                                                        </th>
                                                    ))}
                                                </tr>
                                                </thead>
                                                <tbody>
                                                {chart.rows.map((row, rowIndex) => (
                                                    <tr key={rowIndex}>
                                                        {row.map((cell, index) => (
                                                            <td className={chart.align[index] === 'right' ? 'num' : undefined} key={index}>
                                                                {cell}
                                                            </td>
                                                        ))}
                                                    </tr>
                                                ))}
                                                </tbody>
                                            </table>
                                        </div>
                                    )
                                ) : chart.type === 'topics' ? (
                                    chart.topics.length === 0 ? (
                                        <div className="empty-chart">Insufficient data to generate a chart</div>
                                    ) : (
                                        <div className="horizontal-chart topic-chart">
                                            {chart.topics.map((point, index) => (
                                                <div className="horizontal-row" key={`${point.topic}-${point.tag}`}>
                                                    <div className="horizontal-label">
                                                        <span className="rank-number">{String(index + 1).padStart(2, '0')}</span>
                                                        <span>
                                                            <span>{point.topic}</span>
                                                            {point.tag ? <span className="topic-tag">{point.tag}</span> : null}
                                                        </span>
                                                    </div>
                                                    <div
                                                        className="horizontal-track"
                                                        role="img"
                                                        aria-label={`${point.topic} beside ${point.tag}: ${point.count.toLocaleString('ru-RU')}`}
                                                    >
                                                        <div
                                                            className="horizontal-bar"
                                                            style={{
                                                                width: `${chart.maxCount ? (point.count / chart.maxCount) * 100 : 0}%`,
                                                                backgroundColor: seriesColors[index % seriesColors.length],
                                                            }}
                                                        />
                                                    </div>
                                                    <span className="horizontal-value">
                                                        {compactNumber.format(point.count)}
                                                    </span>
                                                </div>
                                            ))}
                                        </div>
                                    )
                                ) : chart.type === 'bars' ? (
                                    <div className="horizontal-chart">
                                        <div className="percentage-axis" aria-hidden="true">
                                            <span/>
                                            <div>{[0, 25, 50, 75, 100].map((tick) => <span
                                                key={tick}>{tick}%</span>)}</div>
                                        </div>
                                        {chart.resolved.map((point, index) => (
                                            <div className="horizontal-row" key={point.technology}>
                                                <div className="horizontal-label">
                                                    <span
                                                        className="rank-number">{String(index + 1).padStart(2, '0')}</span>
                                                    {point.technology}
                                                </div>
                                                <div
                                                    className="horizontal-track"
                                                    role="img"
                                                    aria-label={`${point.technology}: ${point.percentage.toLocaleString('ru-RU')}%`}
                                                >
                                                    <div
                                                        className="horizontal-bar"
                                                        style={{
                                                            width: `${Math.min(Math.max(point.percentage, 0), 100)}%`,
                                                            backgroundColor: seriesColors[index % seriesColors.length],
                                                        }}
                                                    />
                                                </div>
                                                <span className="horizontal-value">
                                                    {point.percentage.toLocaleString('ru-RU')}%
                                                </span>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <LineChart
                                        periods={chart.periods}
                                        series={chart.series}
                                        showArea={chart.showArea}
                                        yearChange={'yearChange' in chart && chart.yearChange}
                                    />
                                )}
                            </section>
                        </>
                    )}
                </section>
            </main>
        </div>
    )
}

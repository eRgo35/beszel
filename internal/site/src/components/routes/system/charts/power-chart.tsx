// Fork patch: Shelly plug power chart (watts).
import { t } from "@lingui/core/macro"
import LineChartDefault from "@/components/charts/line-chart"
import type { ChartData, SystemStatsRecord } from "@/types"
import { ChartCard } from "../chart-card"

export function PowerChart({
	chartData,
	grid,
	dataEmpty,
}: {
	chartData: ChartData
	grid: boolean
	dataEmpty: boolean
}) {
	if (!chartData.systemStats.some((record) => record.stats?.pw !== undefined)) return null
	return (
		<ChartCard empty={dataEmpty} grid={grid} title={t`Power`} description={t`Power draw measured at the wall plug`}>
			<LineChartDefault
				chartData={chartData}
				dataPoints={[
					{
						label: t`Power`,
						color: 1,
						dataKey: ({ stats }: SystemStatsRecord) => stats?.pw,
					},
				]}
				domain={[0, "auto"]}
				tickFormatter={(value) => `${value} W`}
				contentFormatter={({ value }) => `${value} W`}
			/>
		</ChartCard>
	)
}

import Highcharts from "highcharts";

const text = "#C9CDD3";
const muted = "#9AA0A8";
const grid = "#23272E";

// one dark theme for every Highcharts chart in the app
export function applyChartTheme() {
  Highcharts.setOptions({
    chart: {
      backgroundColor: "transparent",
      style: { fontFamily: '"Space Grotesk", system-ui, sans-serif' },
    },
    title: { style: { color: text } },
    legend: {
      itemStyle: { color: text, fontWeight: "500" },
      itemHoverStyle: { color: "#FFFFFF" },
    },
    xAxis: {
      lineColor: grid,
      tickColor: grid,
      gridLineColor: grid,
      labels: { style: { color: muted } },
      title: { style: { color: muted } },
    },
    yAxis: {
      lineColor: grid,
      tickColor: grid,
      gridLineColor: grid,
      labels: { style: { color: muted } },
      title: { style: { color: muted } },
    },
    tooltip: {
      backgroundColor: "#16191E",
      borderColor: "#2E333B",
      style: { color: "#E8EAED" },
    },
    credits: { enabled: false },
  });
}

package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"ipam/internal/models"
	"os"
	"time"
)

//go:embed assets/chart.min.js
var chartJS string

// VPCReportData contains all data for a VPC report
type VPCReportData struct {
	VPC     models.VPCWithStats
	Pools   []PoolReportData
	Summary SummaryData
}

// PoolReportData contains pool data with its subnets
type PoolReportData struct {
	Pool    models.PoolWithStats
	Subnets []models.Subnet
}

// SummaryData contains aggregated summary statistics
type SummaryData struct {
	TotalVPCs      int
	TotalPools     int
	TotalSubnets   int
	TotalIPs       uint32
	UsedIPs        uint32
	AvailableIPs   uint32
	OverallUtil    float64
	GeneratedAt    time.Time
}

// AllVPCsReportData contains data for all VPCs
type AllVPCsReportData struct {
	VPCs    []VPCReportData
	Summary SummaryData
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>IPAM Report</title>
    <script>{{ .ChartJS }}</script>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 20px;
            min-height: 100vh;
        }
        .container {
            max-width: 1400px;
            margin: 0 auto;
            background: white;
            border-radius: 12px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            overflow: hidden;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px 40px;
        }
        .header h1 {
            font-size: 32px;
            margin-bottom: 5px;
        }
        .header .subtitle {
            opacity: 0.9;
            font-size: 14px;
        }
        .summary {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            padding: 30px 40px;
            background: #f8f9fa;
            border-bottom: 1px solid #dee2e6;
        }
        .summary-card {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .summary-card .label {
            font-size: 12px;
            color: #6c757d;
            text-transform: uppercase;
            letter-spacing: 0.5px;
            margin-bottom: 8px;
        }
        .summary-card .value {
            font-size: 28px;
            font-weight: bold;
            color: #495057;
        }
        .summary-card .sub-value {
            font-size: 14px;
            color: #6c757d;
            margin-top: 5px;
        }
        .content {
            padding: 30px 40px;
        }
        .vpc-section {
            margin-bottom: 40px;
            border: 1px solid #dee2e6;
            border-radius: 8px;
            overflow: hidden;
        }
        .vpc-header {
            background: #495057;
            color: white;
            padding: 20px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .vpc-title {
            font-size: 24px;
            font-weight: bold;
        }
        .vpc-stats {
            display: flex;
            gap: 30px;
            font-size: 14px;
        }
        .vpc-stat {
            text-align: center;
        }
        .vpc-stat .label {
            opacity: 0.8;
            margin-bottom: 5px;
        }
        .vpc-stat .value {
            font-size: 20px;
            font-weight: bold;
        }
        .pool-section {
            padding: 20px;
            border-bottom: 1px solid #dee2e6;
            background: #f8f9fa;
        }
        .pool-section:last-child {
            border-bottom: none;
        }
        .pool-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 15px;
        }
        .pool-title {
            font-size: 18px;
            font-weight: bold;
            color: #495057;
        }
        .pool-cidr {
            font-family: 'Courier New', monospace;
            background: #6c757d;
            color: white;
            padding: 5px 12px;
            border-radius: 4px;
            font-size: 14px;
        }
        .pool-stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
            gap: 15px;
            margin-bottom: 20px;
        }
        .pool-stat-card {
            background: white;
            padding: 12px;
            border-radius: 6px;
            border-left: 4px solid #667eea;
        }
        .pool-stat-card .label {
            font-size: 11px;
            color: #6c757d;
            text-transform: uppercase;
            margin-bottom: 5px;
        }
        .pool-stat-card .value {
            font-size: 18px;
            font-weight: bold;
            color: #495057;
        }
        .utilization-bar {
            height: 30px;
            background: #e9ecef;
            border-radius: 15px;
            overflow: hidden;
            margin: 15px 0;
            position: relative;
        }
        .utilization-fill {
            height: 100%;
            background: linear-gradient(90deg, #10b981 0%, #f59e0b 70%, #ef4444 100%);
            transition: width 0.3s ease;
            display: flex;
            align-items: center;
            justify-content: center;
            color: white;
            font-weight: bold;
            font-size: 14px;
        }
        .util-low { background: #10b981 !important; }
        .util-medium { background: #f59e0b !important; }
        .util-high { background: #ef4444 !important; }
        table {
            width: 100%;
            border-collapse: collapse;
            background: white;
            border-radius: 6px;
            overflow: hidden;
        }
        thead {
            background: #495057;
            color: white;
        }
        th {
            padding: 12px;
            text-align: left;
            font-weight: 600;
            font-size: 13px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        td {
            padding: 12px;
            border-bottom: 1px solid #dee2e6;
            font-size: 14px;
        }
        tbody tr:hover {
            background: #f8f9fa;
        }
        tbody tr:last-child td {
            border-bottom: none;
        }
        .cidr-cell {
            font-family: 'Courier New', monospace;
            color: #667eea;
            font-weight: bold;
        }
        .chart-container {
            margin: 20px 0;
            padding: 20px;
            background: white;
            border-radius: 8px;
            max-width: 400px;
        }
        .no-data {
            padding: 40px;
            text-align: center;
            color: #6c757d;
            font-style: italic;
        }
        .footer {
            padding: 20px 40px;
            background: #f8f9fa;
            border-top: 1px solid #dee2e6;
            text-align: center;
            color: #6c757d;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📊 IPAM Report</h1>
            <div class="subtitle">Generated on {{ .Summary.GeneratedAt.Format "2006-01-02 15:04:05 MST" }}</div>
        </div>

        <div class="summary">
            <div class="summary-card">
                <div class="label">Total VPCs</div>
                <div class="value">{{ .Summary.TotalVPCs }}</div>
            </div>
            <div class="summary-card">
                <div class="label">Total Pools</div>
                <div class="value">{{ .Summary.TotalPools }}</div>
            </div>
            <div class="summary-card">
                <div class="label">Total Subnets</div>
                <div class="value">{{ .Summary.TotalSubnets }}</div>
            </div>
            <div class="summary-card">
                <div class="label">Total IPs</div>
                <div class="value">{{ formatNumber .Summary.TotalIPs }}</div>
            </div>
            <div class="summary-card">
                <div class="label">Used IPs</div>
                <div class="value">{{ formatNumber .Summary.UsedIPs }}</div>
                <div class="sub-value">{{ formatNumber .Summary.AvailableIPs }} available</div>
            </div>
            <div class="summary-card">
                <div class="label">Overall Utilization</div>
                <div class="value">{{ printf "%.2f" .Summary.OverallUtil }}%</div>
            </div>
        </div>

        <div class="content">
            {{ range .VPCs }}
            <div class="vpc-section">
                <div class="vpc-header">
                    <div class="vpc-title">{{ .VPC.Name }}</div>
                    <div class="vpc-stats">
                        <div class="vpc-stat">
                            <div class="label">Pools</div>
                            <div class="value">{{ .VPC.PoolCount }}</div>
                        </div>
                        <div class="vpc-stat">
                            <div class="label">Total IPs</div>
                            <div class="value">{{ formatNumber .VPC.TotalIPs }}</div>
                        </div>
                        <div class="vpc-stat">
                            <div class="label">Used</div>
                            <div class="value">{{ formatNumber .VPC.UsedIPs }}</div>
                        </div>
                        <div class="vpc-stat">
                            <div class="label">Utilization</div>
                            <div class="value">{{ printf "%.2f" .VPC.Utilization }}%</div>
                        </div>
                    </div>
                </div>

                {{ range .Pools }}
                <div class="pool-section">
                    <div class="pool-header">
                        <div class="pool-title">📦 {{ .Pool.Name }}</div>
                        <div class="pool-cidr">{{ .Pool.CIDR }}</div>
                    </div>

                    <div class="pool-stats">
                        <div class="pool-stat-card">
                            <div class="label">Total IPs</div>
                            <div class="value">{{ formatNumber .Pool.TotalIPs }}</div>
                        </div>
                        <div class="pool-stat-card">
                            <div class="label">Used IPs</div>
                            <div class="value">{{ formatNumber .Pool.UsedIPs }}</div>
                        </div>
                        <div class="pool-stat-card">
                            <div class="label">Available IPs</div>
                            <div class="value">{{ formatNumber .Pool.AvailableIPs }}</div>
                        </div>
                        <div class="pool-stat-card">
                            <div class="label">Utilization</div>
                            <div class="value">{{ printf "%.2f" .Pool.Utilization }}%</div>
                        </div>
                    </div>

                    <div class="utilization-bar">
                        <div class="utilization-fill {{ getUtilClass .Pool.Utilization }}" style="width: {{ .Pool.Utilization }}%">
                            {{ if gt .Pool.Utilization 5.0 }}{{ printf "%.1f" .Pool.Utilization }}%{{ end }}
                        </div>
                    </div>

                    {{ if .Subnets }}
                    <table>
                        <thead>
                            <tr>
                                <th>Subnet Name</th>
                                <th>CIDR</th>
                                <th>IP Range</th>
                                <th>Size</th>
                                <th>Created</th>
                            </tr>
                        </thead>
                        <tbody>
                            {{ range .Subnets }}
                            <tr>
                                <td>{{ .Name }}</td>
                                <td class="cidr-cell">{{ .CIDR }}</td>
                                <td class="cidr-cell">{{ ipToString .IPStart }} - {{ ipToString .IPEnd }}</td>
                                <td>{{ formatNumber .Size }} IPs</td>
                                <td>{{ .CreatedAt.Format "2006-01-02 15:04" }}</td>
                            </tr>
                            {{ end }}
                        </tbody>
                    </table>
                    {{ else }}
                    <div class="no-data">No subnets allocated in this pool</div>
                    {{ end }}
                </div>
                {{ end }}

                {{ if not .Pools }}
                <div class="no-data">No pools configured for this VPC</div>
                {{ end }}
            </div>
            {{ end }}

            {{ if not .VPCs }}
            <div class="no-data" style="padding: 60px;">No VPCs found. Create a VPC to get started!</div>
            {{ end }}
        </div>

        <div class="footer">
            Generated by IPAM - Internet Protocol Address Management Tool
        </div>
    </div>
</body>
</html>
`

// templateData wraps report data with embedded assets
type templateData struct {
	AllVPCsReportData
	ChartJS string
}

// GenerateHTMLReport generates an HTML report for all VPCs
func GenerateHTMLReport(data AllVPCsReportData, outputPath string) error {
	funcMap := template.FuncMap{
		"formatNumber": formatNumber,
		"ipToString":   ipToString,
		"getUtilClass": getUtilClass,
	}

	tmpl, err := template.New("report").Funcs(funcMap).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	// Wrap data with embedded Chart.js
	tplData := templateData{
		AllVPCsReportData: data,
		ChartJS:           chartJS,
	}

	if err := tmpl.Execute(file, tplData); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// Helper functions

func formatNumber(n uint32) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.2fM", float64(n)/1000000)
	} else if n >= 1000 {
		return fmt.Sprintf("%.2fK", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

func ipToString(ip uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d",
		(ip>>24)&0xFF,
		(ip>>16)&0xFF,
		(ip>>8)&0xFF,
		ip&0xFF)
}

func getUtilClass(util float64) string {
	if util < 50 {
		return "util-low"
	} else if util < 80 {
		return "util-medium"
	}
	return "util-high"
}

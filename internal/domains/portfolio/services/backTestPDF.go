package services

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

const (
	font = "Helvetica"

	pdfMargin         = 12
	pdfLineSpacing    = 5
	pdfFontSizeXs     = 7
	pdfFontSizeSm     = 8
	pdfFontSizeMd     = 9
	pdfFontSizeLg     = 11
	pdfFontSizeXl     = 20
	pdfBreakHeight    = 14
	pdfRowHeight      = 5.5
	pdfHeaderHeight   = 7
	pdfLineHeight     = 8
	pdfCellPadding    = 2
	pdfSummaryHeaderH = 7
	pdfSummaryRowH    = 5.5
	pdfDateFormat     = "02 Jan 2006"
	pdfSnapshotGap    = 6

	// Compact table metrics keep a 20-holding snapshot together with its 20 trades
	// on a single page.
	pdfTableFontSize = 6.5
	pdfTableRowH     = 5
	pdfTableHeaderH  = 5.5

	pdfHeaderRuleGap   = 1.2
	pdfHeaderBottomGap = 4
	pdfContentTop      = pdfMargin + pdfLineHeight + pdfHeaderRuleGap + pdfHeaderBottomGap
	pdfRuleWidth       = 0.4
	pdfLineWidth       = 0.2

	pdfSpaceXs  = 1.5
	pdfSpaceSm  = 2
	pdfSpaceMd  = 2.5
	pdfSpaceLg  = 3
	pdfSpaceXl  = 4
	pdfSpace2Xl = 6

	holdingPLCol = 7
	tradeSideCol = 3

	colorGreenDark = 130
	colorRed       = 180
	colorWhite     = 255
	colorZebra     = 247
	colorHeaderBg  = 233
	colorRule      = 202
	colorMuted     = 110
	colorAccentR   = 32
	colorAccentG   = 61
	colorAccentB   = 102
)

func (*backTestService) buildPDF(bt *BackTest, portfolio *Portfolio) (*bytes.Buffer, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(pdfMargin, pdfMargin, pdfMargin)
	pdf.SetAutoPageBreak(true, pdfBreakHeight)
	pdf.SetTitle(fmt.Sprintf("Backtest Report - %s", portfolio.Name), true)
	pdf.SetAuthor("Stratifyr", true)
	pdf.SetCreator("Stratifyr Portfolio Service", true)
	pdf.SetSubject("Backtest Report", true)

	addHeaderFooter(pdf, bt)

	pdf.AddPage()
	addCover(pdf, bt, portfolio)
	addShortSummary(pdf, bt)
	addStrategy(pdf, portfolio.Strategy)
	addUniverse(pdf, portfolio.Universe)

	for i, snap := range bt.Snapshots {
		if i > 0 {
			pdf.Ln(pdfSnapshotGap)
		}

		addSnapshot(pdf, snap, bt.Currency)
	}

	var buff bytes.Buffer

	if err := pdf.Output(&buff); err != nil {
		return nil, err
	}

	return &buff, nil
}

func addHeaderFooter(pdf *gofpdf.Fpdf, bt *BackTest) {
	pdf.AliasNbPages("{nb}")

	pdf.SetHeaderFunc(func() {
		left, top, right, _ := pdf.GetMargins()
		pageW, _ := pdf.GetPageSize()
		halfW := (pageW - left - right) / 2

		pdf.SetY(top)
		pdf.SetFont(font, "B", pdfFontSizeMd)
		pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)
		pdf.CellFormat(halfW, pdfLineHeight, "Stratifyr Backtest Report", "", 0, "L", false, 0, "")

		pdf.SetFont(font, "", pdfFontSizeSm)
		pdf.SetTextColor(colorMuted, colorMuted, colorMuted)
		pdf.CellFormat(halfW, pdfLineHeight, fmt.Sprintf(
			"Period: %s to %s",
			bt.StartDate.Format(pdfDateFormat),
			bt.EndDate.Format(pdfDateFormat),
		), "", 1, "R", false, 0, "")

		ruleY := pdf.GetY() + pdfHeaderRuleGap
		pdf.SetDrawColor(colorRule, colorRule, colorRule)
		pdf.SetLineWidth(pdfRuleWidth)
		pdf.Line(left, ruleY, pageW-right, ruleY)
		pdf.SetLineWidth(pdfLineWidth)

		pdf.SetDrawColor(0, 0, 0)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetY(ruleY + pdfHeaderBottomGap)
	})

	pdf.SetFooterFunc(func() {
		left, _, right, _ := pdf.GetMargins()
		pageW, _ := pdf.GetPageSize()
		halfW := (pageW - left - right) / 2

		pdf.SetY(-pdfBreakHeight)
		pdf.SetFont(font, "", pdfFontSizeXs)
		pdf.SetTextColor(colorMuted, colorMuted, colorMuted)
		pdf.CellFormat(halfW, pdfLineSpacing, "Stratifyr Backtest Report", "", 0, "L", false, 0, "")
		pdf.CellFormat(halfW, pdfLineSpacing, fmt.Sprintf("Page %d of {nb}", pdf.PageNo()), "", 0, "R", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	})
}

func addCover(pdf *gofpdf.Fpdf, bt *BackTest, portfolio *Portfolio) {
	const (
		titleH    = 12
		subtitleH = 7
	)

	pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)
	pdf.SetFont(font, "B", pdfFontSizeXl)
	pdf.CellFormat(0, titleH, fmt.Sprintf("Backtest Report - %s", portfolio.Name), "", 1, "L", false, 0, "")

	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(pdfSpaceXl)
	addKPICards(pdf, bt)
	pdf.Ln(pdfSpace2Xl)
}

type pdfCard struct {
	label  string
	value  string
	colorR int
	colorG int
}

func addKPICards(pdf *gofpdf.Fpdf, bt *BackTest) {
	plR, plG := plTextColor(bt.PL)

	cards := []pdfCard{
		{label: fmt.Sprintf("Investment (%s)", bt.Currency), value: formatMoney(bt.Investment, bt.Currency)},
		{label: fmt.Sprintf("Final Value (%s)", bt.Currency), value: formatMoney(bt.Value, bt.Currency)},
		{label: fmt.Sprintf("Charges (%s)", bt.Currency), value: formatMoney(bt.STT, bt.Currency)},
		{label: "Strategy P&L", value: formatPL(bt.PL), colorR: plR, colorG: plG},
	}

	const (
		cardGap = 4.0
		cardH   = 18.0
		cardPad = 3.0
		labelY  = 2.5
		labelH  = 4.0
		valueY  = 8.0
		valueH  = 7.0
	)

	left, _, right, _ := pdf.GetMargins()
	pageW, _ := pdf.GetPageSize()
	cardW := (pageW - left - right - cardGap*float64(len(cards)-1)) / float64(len(cards))
	y := pdf.GetY()

	pdf.SetDrawColor(colorRule, colorRule, colorRule)
	pdf.SetFillColor(colorHeaderBg, colorHeaderBg, colorHeaderBg)

	for i, card := range cards {
		x := left + float64(i)*(cardW+cardGap)
		pdf.Rect(x, y, cardW, cardH, "DF")

		pdf.SetFont(font, "", pdfFontSizeXs)
		pdf.SetTextColor(colorMuted, colorMuted, colorMuted)
		pdf.SetXY(x+cardPad, y+labelY)
		pdf.CellFormat(cardW-2*cardPad, labelH,
			fitText(pdf, card.label, cardW-2*cardPad-2*pdfCellPadding), "", 0, "L", false, 0, "")

		pdf.SetFont(font, "B", pdfFontSizeLg)
		pdf.SetTextColor(card.colorR, card.colorG, 0)
		pdf.SetXY(x+cardPad, y+valueY)
		pdf.CellFormat(cardW-2*cardPad, valueH,
			fitText(pdf, card.value, cardW-2*cardPad-2*pdfCellPadding), "", 0, "L", false, 0, "")
	}

	pdf.SetDrawColor(0, 0, 0)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetXY(left, y+cardH)
}

func addSectionTitle(pdf *gofpdf.Fpdf, title string) {
	left := float64(pdfMargin)

	pdf.SetFillColor(colorAccentR, colorAccentG, colorAccentB)

	pdf.SetFont(font, "B", pdfFontSizeLg)
	pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)
	pdf.SetX(left)
	pdf.CellFormat(0, pdfLineHeight, fitText(pdf, title, pdfUsableWidth(pdf)-pdfSpaceXl), "", 1, "L", false, 0, "")

	pdf.SetTextColor(0, 0, 0)
}

type pdfSummaryRow struct {
	label  string
	value  string
	bold   bool
	colorR int
	colorG int
}

func addShortSummary(pdf *gofpdf.Fpdf, bt *BackTest) {
	addSectionTitle(pdf, "Summary")
	pdf.Ln(pdfSpaceSm)

	left, _, right, _ := pdf.GetMargins()
	pageW, _ := pdf.GetPageSize()
	usable := pageW - left - right

	const (
		columnGap  = 12.0
		leftFrac   = 0.46
		labelFrac  = 0.58
		rightLabel = 0.62
	)

	leftW := usable * leftFrac
	labelW := leftW * labelFrac
	rightW := usable - leftW - columnGap
	rightLabelW := rightW * rightLabel
	rightX := left + leftW + columnGap
	topY := pdf.GetY()

	drawSummaryHeader(pdf, left, topY, leftW, "BACKTEST")
	drawSummaryHeader(pdf, rightX, topY, rightW, "PERFORMANCE")

	stats := summaryStats(bt)
	perf := summaryPerformance(bt)

	for i, row := range stats {
		drawSummaryRow(pdf, left, topY+pdfSummaryHeaderH+float64(i)*pdfSummaryRowH, labelW, leftW-labelW, row)
	}

	for i, row := range perf {
		drawSummaryRow(pdf, rightX, topY+pdfSummaryHeaderH+float64(i)*pdfSummaryRowH,
			rightLabelW, rightW-rightLabelW, row)
	}

	rows := max(len(stats), len(perf))
	pdf.SetXY(left, topY+pdfSummaryHeaderH+float64(rows)*pdfSummaryRowH)
	pdf.Ln(pdfSpaceXl)
}

func summaryStats(bt *BackTest) []pdfSummaryRow {
	holdings := 0
	if len(bt.Snapshots) > 0 {
		holdings = len(bt.Snapshots[0].Holdings)
	}

	return []pdfSummaryRow{
		{label: "Portfolio Size", value: fmt.Sprintf("%d (ranks 1-%d)", holdings, holdings+bt.Buffer)},
		{label: "Rebalance Interval", value: fmt.Sprintf("%d days", bt.RebalanceInterval)},
		{label: "Total Trades", value: fmt.Sprintf("%d (%d days)", bt.Trades, bt.TradeDays)},
		{label: fmt.Sprintf("Charges (%s)", bt.Currency), value: formatMoney(bt.STT, bt.Currency)},
		{label: fmt.Sprintf("Investment (%s)", bt.Currency), value: formatMoney(bt.Investment, bt.Currency)},
		{label: fmt.Sprintf("Final Value (%s)", bt.Currency), value: formatMoney(bt.Value, bt.Currency)},
	}
}

func summaryPerformance(bt *BackTest) []pdfSummaryRow {
	rows := make([]pdfSummaryRow, 0, len(bt.BenchMarks)+1)
	rows = append(rows, performanceRow("Strategy", bt.PL, true))

	for _, benchMark := range bt.BenchMarks {
		rows = append(rows, performanceRow(benchMark.Name, benchMark.PL, false))
	}

	return rows
}

func performanceRow(label string, pl float64, bold bool) pdfSummaryRow {
	r, g := plTextColor(pl)

	return pdfSummaryRow{label: label, value: formatPL(pl), bold: bold, colorR: r, colorG: g}
}

func drawSummaryHeader(pdf *gofpdf.Fpdf, x, y, width float64, title string) {
	pdf.SetFillColor(colorHeaderBg, colorHeaderBg, colorHeaderBg)
	pdf.SetFont(font, "B", pdfFontSizeXs)
	pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)
	pdf.SetXY(x, y)
	pdf.CellFormat(width, pdfSummaryHeaderH, title, "", 0, "C", true, 0, "")
}

func drawSummaryRow(pdf *gofpdf.Fpdf, x, y, labelW, valueW float64, row pdfSummaryRow) {
	style := ""
	if row.bold {
		style = "B"
	}

	pdf.SetDrawColor(colorRule, colorRule, colorRule)
	pdf.SetFont(font, style, pdfFontSizeMd)
	pdf.SetTextColor(colorMuted, colorMuted, colorMuted)
	pdf.SetXY(x, y)
	pdf.CellFormat(labelW, pdfSummaryRowH, fitText(pdf, row.label, labelW-2*pdfCellPadding), "B", 0, "L", false, 0, "")

	pdf.SetTextColor(row.colorR, row.colorG, 0)
	pdf.CellFormat(valueW, pdfSummaryRowH, row.value, "B", 0, "R", false, 0, "")
}

func addStrategy(pdf *gofpdf.Fpdf, strategy *Strategy) {
	addSectionTitle(pdf, fmt.Sprintf("Strategy - %s", strategy.Name))
	pdf.Ln(pdfSpaceSm)

	pdf.SetFont(font, "", pdfFontSizeMd)
	pdf.SetFillColor(colorZebra, colorZebra, colorZebra)
	pdf.MultiCell(0, pdfLineHeight, buildStrategyFormula(strategy), "", "C", true)

	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(pdfSpaceSm)
}

func buildStrategyFormula(strategy *Strategy) string {
	if len(strategy.StrategyMetrics) == 0 {
		return "No metrics configured"
	}

	parts := make([]string, 0, len(strategy.StrategyMetrics))

	for _, metric := range strategy.StrategyMetrics {
		parts = append(parts, fmt.Sprintf("%s x %s(%d)", formatWeight(metric.Weight), metric.Type, metric.Period))
	}

	return strings.Join(parts, "   +   ")
}

func formatWeight(weight float64) string {
	if weight == math.Trunc(weight) {
		return fmt.Sprintf("%.0f%%", weight)
	}

	return fmt.Sprintf("%.1f%%", weight)
}

func addUniverse(pdf *gofpdf.Fpdf, universe *Universe) {
	addSectionTitle(pdf, fmt.Sprintf("Universe - %s", universe.Name))
	pdf.Ln(pdfSpaceSm)

	grouped := groupByIndustry(universe)

	industries := make([]string, 0, len(grouped))
	for industry := range grouped {
		industries = append(industries, industry)
	}

	sort.Strings(industries)

	widths := columnWidths(pdf, []float64{0.26, 0.74})
	drawUniverseHeader(pdf, widths)

	for i, industry := range industries {
		symbols := strings.Join(grouped[industry], ", ")
		label := fmt.Sprintf("%s (%d)", industry, len(grouped[industry]))

		rowH := universeRowHeight(pdf, label, symbols, widths)

		if !rowFits(pdf, rowH) {
			pdf.AddPage()
			drawUniverseHeader(pdf, widths)
		}

		drawUniverseRow(pdf, label, symbols, widths, rowH, i%2 == 1)
	}

	pdf.Ln(pdfLineSpacing)
}

func drawUniverseHeader(pdf *gofpdf.Fpdf, widths []float64) {
	headers := []string{"Industry", "Securities"}
	align := []string{"L", "L"}

	pdf.SetFillColor(colorHeaderBg, colorHeaderBg, colorHeaderBg)
	pdf.SetFont(font, "B", pdfFontSizeXs)
	pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)

	for i, header := range headers {
		pdf.CellFormat(widths[i], pdfHeaderHeight, header, "", 0, align[i], true, 0, "")
	}

	pdf.Ln(-1)
	pdf.SetTextColor(0, 0, 0)
}

func universeRowHeight(pdf *gofpdf.Fpdf, industry, symbols string, widths []float64) float64 {
	lines := len(pdf.SplitLines([]byte(symbols), widths[1]-2*pdfCellPadding))
	labelLines := len(pdf.SplitLines([]byte(industry), widths[0]-2*pdfCellPadding))

	return float64(max(lines, labelLines, 1)) * pdfRowHeight
}

func drawUniverseRow(pdf *gofpdf.Fpdf, industry, symbols string, widths []float64, rowH float64, shade bool) {
	x, y := pdf.GetX(), pdf.GetY()
	totalW := widths[0] + widths[1]

	if shade {
		pdf.SetFillColor(colorZebra, colorZebra, colorZebra)
		pdf.Rect(x, y, totalW, rowH, "F")
	}

	pdf.SetFont(font, "", pdfFontSizeSm)
	pdf.SetTextColor(0, 0, 0)

	pdf.SetXY(x+pdfCellPadding, y)
	pdf.MultiCell(widths[0]-2*pdfCellPadding, pdfRowHeight, industry, "", "L", false)

	pdf.SetXY(x+widths[0]+pdfCellPadding, y)
	pdf.MultiCell(widths[1]-2*pdfCellPadding, pdfRowHeight, symbols, "", "L", false)

	pdf.SetDrawColor(colorRule, colorRule, colorRule)
	pdf.Line(x, y+rowH, x+totalW, y+rowH)
	pdf.SetXY(x, y+rowH)
}

func groupByIndustry(u *Universe) map[string][]string {
	m := make(map[string][]string)

	for _, us := range u.UniverseSecurities {
		industry := us.Industry
		symbol := us.Symbol

		if industry == "" {
			industry = "Others"
		}

		m[industry] = append(m[industry], symbol)
	}

	for _, securities := range m {
		slices.SortFunc(securities, strings.Compare)
	}

	return m
}

func addSnapshot(pdf *gofpdf.Fpdf, snap *Snapshot, currency string) {
	pdf.SetFont(font, "", pdfFontSizeSm)

	blockH := snapshotHeight(pdf, snap, currency)

	// Keep a rebalance date's header, holdings and trades on one page when they fit
	// together. A block taller than a whole page still has to split, so never break
	// a page that is already empty.
	if !rowFits(pdf, blockH) && pdf.GetY() > pdfContentTop {
		pdf.AddPage()
	}

	addSectionTitle(pdf, snap.Date.Format(pdfDateFormat))
	pdf.Ln(pdfSpaceXs)

	pdf.SetFont(font, "", pdfFontSizeSm)
	pdf.SetTextColor(colorMuted, colorMuted, colorMuted)
	pdf.MultiCell(0, pdfRowHeight, snapshotStats(snap, currency), "", "L", false)

	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(pdfSpaceMd)

	addHoldingsTable(pdf, snap, currency)
	addTradesTable(pdf, snap.Date, snap.Trades, currency)
}

func snapshotHeight(pdf *gofpdf.Fpdf, snap *Snapshot, currency string) float64 {
	statsLines := len(pdf.SplitLines([]byte(snapshotStats(snap, currency)), pdfUsableWidth(pdf)))
	height := pdfLineHeight + pdfSpaceXs + float64(max(statsLines, 1))*pdfRowHeight + pdfSpaceMd
	height += pdfTableHeaderH + float64(len(snap.Holdings))*pdfTableRowH

	if len(snap.Trades) > 0 {
		height += pdfSpaceLg + tradesHeight(len(snap.Trades))
	}

	return height
}

func tradesHeight(trades int) float64 {
	return pdfLineHeight + pdfTableHeaderH + float64(trades)*pdfTableRowH
}

func snapshotStats(snap *Snapshot, currency string) string {
	return fmt.Sprintf("Trades %d   |   Charges %s   |   Cash %s   |   Invested %s   |   Value %s   |   P&L %s",
		len(snap.Trades),
		formatMoney(snap.STT, currency),
		formatMoney(snap.CashBalance, currency),
		formatMoney(snap.Invested, currency),
		formatMoney(snap.Value, currency),
		formatPL(snap.PL),
	)
}

func addHoldingsTable(pdf *gofpdf.Fpdf, snap *Snapshot, currency string) {
	headers := []string{
		"Rank", "Symbol", "Qty",
		fmt.Sprintf("Avg (%s)", currency),
		fmt.Sprintf("LTP (%s)", currency),
		fmt.Sprintf("Invested (%s)", currency),
		fmt.Sprintf("Value (%s)", currency),
		"P&L (%)",
		"Streak",
	}
	align := []string{"C", "L", "R", "R", "R", "R", "R", "R", "C"}
	widths := columnWidths(pdf, []float64{0.06, 0.16, 0.08, 0.12, 0.12, 0.15, 0.15, 0.09, 0.07})

	maxPL := maxAbsPL(snap.Holdings)
	title := fmt.Sprintf("Holdings - %s", snap.Date.Format(pdfDateFormat))

	if !rowFits(pdf, pdfTableHeaderH+pdfTableRowH) {
		pdf.AddPage()
		drawTableCaption(pdf, title)
	}

	drawTableHeader(pdf, headers, align, widths)
	pdf.SetFont(font, "", pdfTableFontSize)

	for i, holding := range snap.Holdings {
		if !rowFits(pdf, pdfTableRowH) {
			pdf.AddPage()
			drawTableContinuation(pdf, title)
			drawTableHeader(pdf, headers, align, widths)
			pdf.SetFont(font, "", pdfTableFontSize)
		}

		drawHoldingRow(pdf, holding, currency, widths, align, i%2 == 1, maxPL)
	}

	pdf.SetDrawColor(0, 0, 0)
}

func drawHoldingRow(pdf *gofpdf.Fpdf, holding *SnapShotHolding, currency string,
	widths []float64, align []string, shade bool, maxPL float64) {
	row := []string{
		strconv.Itoa(holding.ZRank),
		fitText(pdf, holding.Symbol, widths[1]-2*pdfCellPadding),
		strconv.Itoa(holding.Quantity),
		formatMoney(holding.AvgPrice, currency),
		formatMoney(holding.LTP, currency),
		formatMoney(float64(holding.Quantity)*holding.AvgPrice, currency),
		formatMoney(float64(holding.Quantity)*holding.LTP, currency),
		formatPL(holding.PL),
		strconv.Itoa(holding.Streak),
	}

	fillPL, plR, plG, plB := setPLFillDynamic(holding.PL, maxPL)
	textR, textG := plTextColor(holding.PL)

	for i, value := range row {
		if i == holdingPLCol {
			filled := fillPL || shade
			if fillPL {
				pdf.SetFillColor(plR, plG, plB)
			} else if shade {
				pdf.SetFillColor(colorZebra, colorZebra, colorZebra)
			}

			pdf.SetTextColor(textR, textG, 0)
			pdf.CellFormat(widths[i], pdfTableRowH, value, "B", 0, align[i], filled, 0, "")

			continue
		}

		if shade {
			pdf.SetFillColor(colorZebra, colorZebra, colorZebra)
		}

		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(widths[i], pdfTableRowH, value, "B", 0, align[i], shade, 0, "")
	}

	pdf.Ln(-1)
}

func addTradesTable(pdf *gofpdf.Fpdf, date time.Time, trades []*Trade, currency string) {
	if len(trades) == 0 {
		return
	}

	// A rebalance date's trades stay on the page they start on. If the whole table
	// does not fit in the space left, move it to a fresh page instead of splitting it
	// half way down the current one.
	pdf.Ln(pdfSpaceLg)

	if !rowFits(pdf, tradesHeight(len(trades))) && pdf.GetY() > pdfContentTop+pdfSpaceLg {
		pdf.AddPage()
	}

	title := fmt.Sprintf("Trades - %s (%d)", date.Format(pdfDateFormat), len(trades))

	pdf.SetFont(font, "B", pdfFontSizeMd)
	pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)
	pdf.CellFormat(0, pdfLineHeight, fitText(pdf, title, pdfUsableWidth(pdf)-pdfSpaceXl), "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)

	headers := []string{
		"#", "Rank", "Symbol", "Side", "Action", "Qty",
		fmt.Sprintf("Price (%s)", currency),
		fmt.Sprintf("Value (%s)", currency),
		fmt.Sprintf("Charges (%s)", currency),
		"Reason",
	}
	align := []string{"C", "C", "L", "C", "C", "R", "R", "R", "R", "L"}
	widths := columnWidths(pdf, []float64{0.04, 0.05, 0.11, 0.08, 0.08, 0.06, 0.12, 0.13, 0.11, 0.22})

	drawTableHeader(pdf, headers, align, widths)
	pdf.SetFont(font, "", pdfTableFontSize)

	for i, trade := range trades {
		if !rowFits(pdf, pdfTableRowH) {
			pdf.AddPage()
			drawTableContinuation(pdf, fmt.Sprintf("Trades - %s", date.Format(pdfDateFormat)))
			drawTableHeader(pdf, headers, align, widths)
			pdf.SetFont(font, "", pdfTableFontSize)
		}

		drawTradeRow(pdf, trade, currency, widths, align, i%2 == 1)
	}

	pdf.SetDrawColor(0, 0, 0)
}

func drawTradeRow(pdf *gofpdf.Fpdf, trade *Trade, currency string, widths []float64, align []string, shade bool) {
	row := []string{
		strconv.Itoa(trade.SNO),
		strconv.Itoa(trade.ZRank),
		fitText(pdf, trade.Symbol, widths[2]-2*pdfCellPadding),
		trade.Trade,
		trade.Action,
		strconv.Itoa(trade.Quantity),
		formatMoney(trade.Price, currency),
		formatMoney(trade.Price*float64(trade.Quantity), currency),
		formatMoney(trade.STT, currency),
		fitText(pdf, trade.Reason, widths[9]-2*pdfCellPadding),
	}

	for i, value := range row {
		if shade {
			pdf.SetFillColor(colorZebra, colorZebra, colorZebra)
		}

		switch i {
		case tradeSideCol:
			if trade.Trade == tradeTypeBuy {
				pdf.SetTextColor(0, colorGreenDark, 0)
			} else {
				pdf.SetTextColor(colorRed, 0, 0)
			}
		default:
			pdf.SetTextColor(0, 0, 0)
		}

		pdf.CellFormat(widths[i], pdfTableRowH, value, "B", 0, align[i], shade, 0, "")
	}

	pdf.Ln(-1)
}

func drawTableHeader(pdf *gofpdf.Fpdf, headers, align []string, widths []float64) {
	pdf.SetFillColor(colorHeaderBg, colorHeaderBg, colorHeaderBg)
	pdf.SetFont(font, "B", pdfTableFontSize)
	pdf.SetTextColor(colorAccentR, colorAccentG, colorAccentB)
	pdf.SetDrawColor(colorRule, colorRule, colorRule)

	for i, header := range headers {
		pdf.CellFormat(widths[i], pdfTableHeaderH, header, "B", 0, align[i], true, 0, "")
	}

	pdf.Ln(-1)
}

func drawTableContinuation(pdf *gofpdf.Fpdf, title string) {
	drawTableCaption(pdf, fmt.Sprintf("%s (continued)", title))
}

func drawTableCaption(pdf *gofpdf.Fpdf, title string) {
	pdf.SetFont(font, "", pdfFontSizeXs)
	pdf.SetTextColor(colorMuted, colorMuted, colorMuted)
	pdf.CellFormat(0, pdfLineSpacing, title, "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
}

func columnWidths(pdf *gofpdf.Fpdf, weights []float64) []float64 {
	usable := pdfUsableWidth(pdf)

	var total float64

	for _, weight := range weights {
		total += weight
	}

	widths := make([]float64, len(weights))

	for i, weight := range weights {
		widths[i] = usable * weight / total
	}

	return widths
}

func pdfUsableWidth(pdf *gofpdf.Fpdf) float64 {
	left, _, right, _ := pdf.GetMargins()
	pageW, _ := pdf.GetPageSize()

	return pageW - left - right
}

func rowFits(pdf *gofpdf.Fpdf, height float64) bool {
	_, pageH := pdf.GetPageSize()

	return pdf.GetY()+height <= pageH-pdfBreakHeight
}

func setPLFillDynamic(pl, maxPL float64) (fill bool, r, g, b int) {
	if pl == 0 {
		return false, colorWhite, colorWhite, colorWhite
	}

	const (
		minBase = 250 // lightest shade of the heat map
		maxBase = 196 // darkest shade of the heat map
	)

	intensity := math.Min(math.Abs(pl)/maxPL, 1.0)
	v := int(float64(minBase) - intensity*float64(minBase-maxBase))

	if pl > 0 {
		return true, v, colorWhite, v // green shades
	}

	return true, colorWhite, v, v // red shades
}

func plTextColor(pl float64) (r, g int) {
	if pl > 0 {
		return 0, colorGreenDark
	}

	if pl < 0 {
		return colorRed, 0
	}

	return 0, 0
}

func maxAbsPL(holdings []*SnapShotHolding) float64 {
	maxPL := 0.0
	for _, h := range holdings {
		if math.Abs(h.PL) > maxPL {
			maxPL = math.Abs(h.PL)
		}
	}

	if maxPL == 0 {
		return 1
	}

	return maxPL
}

func fitText(pdf *gofpdf.Fpdf, text string, width float64) string {
	if pdf.GetStringWidth(text) <= width {
		return text
	}

	const ellipsis = "..."

	available := width - pdf.GetStringWidth(ellipsis)
	if available <= 0 {
		return ellipsis
	}

	runes := []rune(text)

	for len(runes) > 0 {
		runes = runes[:len(runes)-1]

		if pdf.GetStringWidth(string(runes)) <= available {
			return string(runes) + ellipsis
		}
	}

	return ellipsis
}

func formatMoney(amount float64, currency string) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	whole, fraction, _ := strings.Cut(fmt.Sprintf("%.2f", amount), ".")

	if whole == "0" && fraction == "00" {
		sign = ""
	}

	return sign + groupDigits(whole, currency == currencyINR) + "." + fraction
}

func groupDigits(digits string, indian bool) string {
	const (
		indianGroup  = 2
		westernGroup = 3
		lastGroup    = 3
	)

	if len(digits) <= lastGroup {
		return digits
	}

	groupSize := westernGroup
	if indian {
		groupSize = indianGroup
	}

	groups := make([]string, 0, 1+len(digits)/groupSize)
	groups = append(groups, digits[len(digits)-lastGroup:])

	rest := digits[:len(digits)-lastGroup]
	for len(rest) > groupSize {
		groups = append([]string{rest[len(rest)-groupSize:]}, groups...)
		rest = rest[:len(rest)-groupSize]
	}

	groups = append([]string{rest}, groups...)

	return strings.Join(groups, ",")
}

func formatPL(pl float64) string {
	if pl > 0 {
		return fmt.Sprintf("+%.2f%%", pl)
	} else if pl < 0 {
		return fmt.Sprintf("%.2f%%", pl)
	}

	return "0.00%"
}

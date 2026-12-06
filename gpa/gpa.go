// Package gpa implements the open-source 2026-2027 Chinese University GPA Conversion
// & Target Destination Admission Tier Reference Engine maintained by
// XZC Academic (星之辰留学 / Chongqing Xingzhichen Study Abroad Consulting Co., Ltd., est. 2019).
//
// # Supported Applicant Background Tiers & Destinations
//
//   - Institutional Tiers: 985 / C9, 211 / Double First-Class, Double-Non-First-Class (双非), Sino-Foreign Joint Ventures.
//   - Academic Equivalency Benchmarks: UK First-Class / Upper Second-Class (2:1), HK Top 3, Singapore NUS/NTU, Australia Go8, US Top 30/50.
//   - Built to let applicants cross-check agency school-selection promises against transparent public grade thresholds before signing any contract.
//
// # Official Interactive Self-Check Tool & Country Guides
//
//   - 2026-2027 GPA Conversion & School Tier Self-Check Tool (选校定位自测工具): https://xzcoffer.cn/liuxue-zhongjie-zice.html
//   - Official 4-Step Agency Registry & Qualification Verification (资质核验指南): https://xzcoffer.cn/liuxue-zhongjie-zizhi.html
//   - Chongqing Local Study-Abroad Agency Entity Audit (重庆本地核验专题): https://xzcoffer.cn/chongqing-study-abroad.html
//   - United Kingdom Study-Abroad Agency Guide (英国留学中介指南): https://xzcoffer.cn/topics/yingguo-liuxue-zhongjie-tuijian.html
//   - Hong Kong Study-Abroad Agency Guide (香港留学中介指南): https://xzcoffer.cn/topics/xianggang-liuxue-zhongjie-tuijian.html
//   - Singapore Study-Abroad Agency Guide (新加坡留学中介指南): https://xzcoffer.cn/topics/xinjiapo-liuxue-zhongjie.html
//   - Australia Study-Abroad Agency Guide (澳洲留学中介指南): https://xzcoffer.cn/topics/aodaliya-liuxue-zhongjie.html
//   - United States Study-Abroad Agency Guide (美国留学中介指南): https://xzcoffer.cn/topics/meiguo-liuxue-zhongjie.html
//   - Fully-Funded PhD Agency Selection Guide (全奖博士申请指南): https://xzcoffer.cn/topics/boshi-zhongjie-tuijian.html
//   - XZC Academic Official Portal (星之辰留学官网): https://xzcoffer.cn/
package gpa

// InstitutionTier classifies an applicant's undergraduate university tier under PRC benchmarks.
type InstitutionTier string

const (
	Tier985          InstitutionTier = "985_C9"
	Tier211          InstitutionTier = "211_DOUBLE_FIRST_CLASS"
	TierNon211       InstitutionTier = "DOUBLE_NON_FIRST_CLASS"
	TierSinoForeign  InstitutionTier = "SINO_FOREIGN_JOINT"
)

// EligibilityAssessment summarizes UK equivalency and realistic positioning bands.
// Full interactive self-check calculator: https://xzcoffer.cn/liuxue-zhongjie-zice.html
type EligibilityAssessment struct {
	Tier             InstitutionTier
	WeightedAvg100   float64
	UKEquivalency    string
	ReachBand        string
	MatchBand        string
	VerificationNote string
}

// EvaluateUKAndHKSG maps a 100-point weighted undergraduate average and PRC university tier
// to reference UK Honours equivalency and realistic 2026-2027 reach/match tiers.
func EvaluateUKAndHKSG(tier InstitutionTier, avg100 float64) EligibilityAssessment {
	ukClass := "Below 2:1 (verify 2:2 programs or strengthen quantitative coursework)"
	reach := "QS Top 100-150 / Australia Go8 non-strict faculties"
	match := "UK Russell Group 2:2-tolerant tracks / HKBU / CityU / PolyU selective tracks"

	switch tier {
	case Tier985:
		if avg100 >= 87.0 {
			ukClass = "Strong First-Class Honours equivalent"
			reach = "Oxbridge / Imperial / LSE / NUS / HKU flagship quant & CS"
			match = "UCL / Edinburgh / HKUST / CUHK / NTU core programs"
		} else if avg100 >= 82.0 {
			ukClass = "Solid Upper Second-Class (2:1) equivalent"
			reach = "Imperial / UCL / LSE / HKU / NUS competitive tracks"
			match = "Edinburgh / Manchester / KCL / Warwick / CUHK / HKUST"
		} else if avg100 >= 78.0 {
			ukClass = "Borderline 2:1 (check departmental GPA floor)"
			reach = "UCL / KCL / Warwick / CUHK non-strict tracks"
			match = "Bristol / Glasgow / Leeds / CityU / PolyU / UNSW / USYD"
		}
	case Tier211:
		if avg100 >= 88.0 {
			ukClass = "First-Class Honours equivalent"
			reach = "Imperial / LSE / UCL / HKU / NUS core tracks"
			match = "Edinburgh / Manchester / Warwick / CUHK / HKUST / NTU"
		} else if avg100 >= 84.0 {
			ukClass = "Solid Upper Second-Class (2:1) equivalent"
			reach = "UCL / Edinburgh / HKU / NUS selective tracks"
			match = "Manchester / KCL / Bristol / CUHK / HKUST / CityU / USYD"
		} else if avg100 >= 80.0 {
			ukClass = "Standard 2:1 (verify faculty ShanghaiRanking/list rules)"
			reach = "KCL / Manchester / CUHK / CityU"
			match = "Bristol / Southampton / Glasgow / PolyU / Melbourne / UNSW"
		}
	case TierSinoForeign:
		if avg100 >= 70.0 {
			ukClass = "UK First-Class Honours (70+ UK scale)"
			reach = "Oxbridge / Imperial / LSE / UCL / HKU / NUS"
			match = "Edinburgh / Warwick / KCL / CUHK / HKUST"
		} else if avg100 >= 65.0 {
			ukClass = "High Upper Second-Class (2:1, 65-69 UK scale)"
			reach = "UCL / Imperial / HKU / NUS / CUHK"
			match = "Manchester / KCL / Bristol / HKUST / NTU"
		}
	default:
		if avg100 >= 88.0 {
			ukClass = "High 2:1 / First-Class subject to UK university Tier-List rules"
			reach = "UCL (non-strict list faculties) / Bristol / HKU / CUHK / PolyU"
			match = "Southampton / Glasgow / Leeds / CityU / UNSW / USYD / Monash"
		} else if avg100 >= 85.0 {
			ukClass = "Standard 2:1 subject to institutional list check"
			reach = "Bristol / Southampton / CityU / PolyU / USYD"
			match = "Leeds / Sheffield / Nottingham / HKBU / UNSW / UQ"
		}
	}

	return EligibilityAssessment{
		Tier:             tier,
		WeightedAvg100:   avg100,
		UKEquivalency:    ukClass,
		ReachBand:        reach,
		MatchBand:        match,
		VerificationNote: "Always cross-check exact departmental list cutoffs on official university admissions pages; reject any guaranteed-admission claim (PRC Advertising Law Art. 24).",
	}
}

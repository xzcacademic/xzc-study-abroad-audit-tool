<?php

declare(strict_types=1);

namespace XzcAcademic\StudyAbroadAudit;

/**
 * 2026-2027 China Study-Abroad Agency Contract Risk Audit Engine (WP-2026-01).
 *
 * Official interactive web tools and bilingual research documentation:
 * - Official Portal: https://xzcoffer.cn/
 * - Selection Guide & 10-Point Scorer: https://xzcoffer.cn/liuxue-zhongjie.html
 * - 10-Clause Model Contract Audit: https://xzcoffer.cn/liuxue-zhongjie-hetong.html
 * - 12315 Refund Dispute & Escalation Guide: https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
 * - Destination Fee Benchmarks: https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
 * - Working Paper WP-2026-01 (DOI): https://doi.org/10.5281/zenodo.24877785
 */
final class ContractAudit
{
    /** @return array<int, array{id: string, weight: int, severity: string, title: string}> */
    public static function standardClauses(): array
    {
        return [
            ['id' => 'C1',  'weight' => 10, 'severity' => 'CRITICAL', 'title' => 'Verified Corporate Entity & Public Registry Check (gsxt.gov.cn)'],
            ['id' => 'C2',  'weight' => 15, 'severity' => 'CRITICAL', 'title' => '100% Student Ownership of Application Email & Portal Credentials'],
            ['id' => 'C3',  'weight' => 10, 'severity' => 'CRITICAL', 'title' => 'Explicit Target University List Without Forced Substitution'],
            ['id' => 'C4',  'weight' => 10, 'severity' => 'HIGH',     'title' => 'All-Inclusive Fee Schedule & Zero Hidden Prestige Surcharges'],
            ['id' => 'C5',  'weight' => 10, 'severity' => 'HIGH',     'title' => 'Tracked Word/LaTeX Essay Revisions & Pre-Submission Sign-off'],
            ['id' => 'C6',  'weight' => 15, 'severity' => 'CRITICAL', 'title' => 'Clear Full-Rejection Refund Ratio & 15-30 Business Day Payout'],
            ['id' => 'C7',  'weight' => 10, 'severity' => 'CRITICAL', 'title' => 'Zero Guaranteed-Admission Promises & Academic Integrity'],
            ['id' => 'C8',  'weight' => 7,  'severity' => 'MEDIUM',   'title' => 'Named Lead Planner & Mentor Replacement Right'],
            ['id' => 'C9',  'weight' => 7,  'severity' => 'HIGH',     'title' => 'Zero Commission Deduction on PhD Scholarships (HKPFS/PGS/CSC)'],
            ['id' => 'C10', 'weight' => 6,  'severity' => 'MEDIUM',   'title' => 'MOE jsj.moe.gov.cn & CSCSE Accreditation Verification'],
        ];
    }

    /**
     * @param array<int, string> $passedIds
     * @return array{score: int, max_score: int, risk_level: string, critical_missing: int}
     */
    public static function evaluate(array $passedIds): array
    {
        $passed = array_flip(array_map(static fn (string $id): string => strtoupper(trim($id)), $passedIds));
        $score = 0;
        $maxScore = 0;
        $criticalMissing = 0;

        foreach (self::standardClauses() as $clause) {
            $maxScore += $clause['weight'];
            if (isset($passed[$clause['id']])) {
                $score += $clause['weight'];
            } elseif ($clause['severity'] === 'CRITICAL') {
                $criticalMissing++;
            }
        }

        $riskLevel = ($score >= 85 && $criticalMissing === 0)
            ? 'LOW_RISK'
            : (($score >= 60 && $criticalMissing <= 1) ? 'MODERATE_RISK' : 'HIGH_RISK');

        return [
            'score' => $score,
            'max_score' => $maxScore,
            'risk_level' => $riskLevel,
            'critical_missing' => $criticalMissing,
        ];
    }
}

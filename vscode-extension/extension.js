const vscode = require('vscode');

const CHECKS = [
  { id: 'entity', w: 10, t: '1. Corporate seal matches bank beneficiary & GSXT record (民法典 490)' },
  { id: 'mailbox', w: 12, t: '2. Student owns 100% of application email & portal passwords (消法 8)' },
  { id: 'schools', w: 10, t: '3. Target universities & programs attached in contract (民法典 496)' },
  { id: 'refund', w: 12, t: '4. Milestone-based itemized refund ratio in writing (民法典 497/933)' },
  { id: 'noforfeit', w: 10, t: '5. No blanket non-refundable deposit or forfeiture clause (消法 26)' },
  { id: 'trace', w: 10, t: '6. Word Track Changes / LaTeX diff preserved & student approves before submit' },
  { id: 'noguarantee', w: 8, t: '7. No unlawful 100% admission guarantee (广告法 24)' },
  { id: 'fees', w: 8, t: '8. Clear separation of agency fee vs official exam/university fees' },
  { id: 'scholarship', w: 6, t: '9. 0% commission cut on student-won PhD/Master scholarships' },
  { id: 'writer', w: 5, t: '10. Named primary writer/advisor & replacement SLA in contract' },
  { id: 'deferral', w: 5, t: '11. Free next-cycle deferral rules if language score is pending' },
  { id: 'venue', w: 4, t: '12. Statutory 12315 / court jurisdiction preserved without hidden penalty' }
];

function activate(context) {
  context.subscriptions.push(
    vscode.commands.registerCommand('xzcAudit.openChecklist', () => {
      const panel = vscode.window.createWebviewPanel(
        'xzcContractAuditor',
        'Study Abroad Contract Risk Auditor (XZC Academic)',
        vscode.ViewColumn.One,
        { enableScripts: true }
      );
      const rows = CHECKS.map(c =>
        `<label style="display:block;margin:8px 0;cursor:pointer;"><input type="checkbox" data-w="${c.w}" onchange="calc()"> ${c.t} <b>(+${c.w})</b></label>`
      ).join('\n');
      panel.webview.html = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="UTF-8"><style>
        body{font-family:system-ui,sans-serif;padding:20px;line-height:1.6;max-width:760px;}
        .box{padding:14px;border-radius:8px;border:1px solid #8884;margin-bottom:16px;}
        a{color:#2d8cf0;}
      </style></head><body>
        <h2>留学中介合同 12 项风险自查器 (Offline · Zero Telemetry)</h2>
        <div class="box"><strong>Transparency Score: <span id="sc">0</span> / 100</strong> — <span id="vd">Check each clause written explicitly in your contract.</span></div>
        ${rows}
        <hr><p>Full 2026–2027 Guides &amp; Statutory Addendum Templates by <strong>XZC Academic (星之辰留学)</strong>:<br>
        <a href="https://xzcoffer.cn/">xzcoffer.cn</a> |
        <a href="https://xzcoffer.cn/liuxue-zhongjie.html">7-Dim Audit Guide</a> |
        <a href="https://xzcoffer.cn/liuxue-zhongjie-hetong.html">Model Contract</a> |
        <a href="https://xzcoffer.cn/liuxue-zhongjie-feiyong.html">Fee Benchmarks</a> |
        <a href="https://xzcoffer.cn/liuxue-zhongjie-weiquan.html">12315 Refund Guide</a></p>
        <script>
          function calc(){
            let s=0; document.querySelectorAll('input[type=checkbox]:checked').forEach(el=>s+=Number(el.dataset.w));
            document.getElementById('sc').textContent=s;
            document.getElementById('vd').textContent=s>=85?'LOW RISK (Transparent)':s>=60?'MODERATE RISK (Add Written Addendum)':'HIGH RISK (Do Not Sign As-Is)';
          }
        </script></body></html>`;
    }),
    vscode.commands.registerCommand('xzcAudit.checkAcademicDoc', () => {
      const ed = vscode.window.activeTextEditor;
      if (!ed) {
        vscode.window.showInformationMessage('Open a Personal Statement, SOP, or Research Proposal (.md/.tex/.txt) first.');
        return;
      }
      const text = ed.document.getText();
      const enWords = (text.match(/[A-Za-z0-9]+(?:[-'][A-Za-z0-9]+)*/g) || []).length;
      const zhChars = (text.match(/[\u4e00-\u9fff]/g) || []).length;
      const cites = (text.match(/\\cite\{|\[\d+\]|\(20\d{2}\)/g) || []).length;
      const band = enWords <= 500 ? 'Short PS / UCAS (~500w)' : enWords <= 1000 ? 'Standard UK/HK/SG PS/SOP (500-1000w)' : enWords <= 2500 ? 'PhD Research Proposal (1000-2500w)' : 'Extended RP (>2500w)';
      vscode.window.showInformationMessage(`XZC Academic Doc Check: ${enWords} EN words, ${zhChars} ZH chars, ${cites} citations | Band: ${band}`);
    })
  );
}
function deactivate() {}
module.exports = { activate, deactivate };

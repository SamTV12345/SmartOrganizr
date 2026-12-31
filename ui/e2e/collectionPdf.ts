import type { Browser } from "@playwright/test";

// A PDF with the parts of a piece: flute, blank page, two clarinets with two pages each, horn.

const staves = `<div style="margin-top:14mm">${`<div style="height:8mm;margin:0 0 14mm;background:repeating-linear-gradient(#000 0 .3mm,#fff .3mm 2mm)"></div>`.repeat(9)}</div>`;
const sheet = (part: string, title = "", number = "") =>
    `<section style="box-sizing:border-box;width:210mm;height:296mm;padding:12mm 15mm;background:#fff;color:#000;font-family:serif;break-after:page;overflow:hidden">
        <div style="display:flex;justify-content:space-between;font-size:13pt"><span>${part}</span><span>${number}</span></div>
        <h1 style="text-align:center;margin:0;font-size:24pt;font-weight:bold">${title}</h1>${staves}</section>`;
const blank = `<section style="height:296mm;break-after:page;background:#fff"></section>`;

const SHEETS = [
    sheet("Flute", "Trumpet Voluntary"),
    blank,
    sheet("1st Clarinet in Bb", "Trumpet Voluntary"),
    sheet("1st Clarinet in Bb", "", "2"),
    sheet("2. Klarinette in B", "Trumpet Voluntary"),
    sheet("", "", "2"),
    sheet("Horn in F", "Trumpet Voluntary"),
];

/** The sheets as a PDF: with text in it, or as pictures like from a scanner. */
export const collection = async (browser: Browser, scanned: boolean): Promise<Buffer> => {
    const page = await browser.newPage({ deviceScaleFactor: 2 });
    await page.setContent(`<style>@page{size:A4;margin:0}body{margin:0}img{display:block}</style>${SHEETS.join("")}`);
    if (scanned) {
        const pictures = [];
        for (const section of await page.locator("section").all()) pictures.push((await section.screenshot({ type: "jpeg", quality: 70 })).toString("base64"));
        // Slightly crooked and grey.
        await page.setContent(`<style>@page{size:A4;margin:0}body{margin:0}div{width:210mm;height:296mm;overflow:hidden;break-after:page;background:#ddd}img{width:100%;transform:rotate(.7deg);filter:brightness(.88)}</style>${pictures.map((p) => `<div><img src="data:image/jpeg;base64,${p}"></div>`).join("")}`);
    }
    const pdf = await page.pdf({ preferCSSPageSize: true, printBackground: true });
    await page.close();
    return pdf;
};

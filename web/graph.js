"use strict";

const W = 150, H = 56, GAP_X = 50, GAP_Y = 110, PAD = 40;
const svg = document.getElementById("graph");
const button = document.getElementById("refresh");
const message = document.getElementById("message");

function el(tag, attrs, parent, text) {
  const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [key, value] of Object.entries(attrs)) node.setAttribute(key, value);
  if (text !== undefined) node.textContent = text;
  parent.appendChild(node);
  return node;
}

// Rows are the distance to the root; unreachable nodes go in a last row.
function layers(graph) {
  const depth = new Map(graph.nodes.filter((n) => n.root).map((n) => [n.name, 0]));
  const queue = [...depth.keys()];
  while (queue.length) {
    const name = queue.shift();
    for (const { from, to } of graph.links) {
      const next = from === name ? to : to === name ? from : null;
      if (next !== null && !depth.has(next)) {
        depth.set(next, depth.get(name) + 1);
        queue.push(next);
      }
    }
  }
  const last = depth.size ? Math.max(...depth.values()) + 1 : 0;
  const rows = [];
  for (const n of graph.nodes) (rows[depth.get(n.name) ?? last] ??= []).push(n);
  return rows;
}

function draw(graph) {
  svg.replaceChildren();
  const rows = layers(graph);
  const widest = Math.max(...rows.map((r) => r.length));
  const width = widest * (W + GAP_X) - GAP_X + PAD * 2;
  const height = rows.length * (H + GAP_Y) + PAD;
  svg.setAttribute("viewBox", `0 0 ${width} ${height}`);
  svg.setAttribute("width", width);

  const defs = el("defs", {}, svg);
  const marker = el("marker", { id: "arrow", viewBox: "0 0 10 10", refX: 9, refY: 5,
    markerWidth: 5, markerHeight: 5, orient: "auto-start-reverse" }, defs);
  el("path", { d: "M0 0 L10 5 L0 10 z" }, marker);

  const at = new Map();
  rows.forEach((row, y) => {
    const left = (width - (row.length * (W + GAP_X) - GAP_X)) / 2;
    row.forEach((n, x) => at.set(n.name, { x: left + x * (W + GAP_X), y: PAD + y * (H + GAP_Y), row: y, col: x }));
  });

  for (const link of graph.links) {
    let a = at.get(link.from), b = at.get(link.to);
    let d;
    if (a.row === b.row) {
      // Same row: curve below the boxes, deeper the further apart they are.
      const bend = a.y + H + 25 + 25 * Math.abs(a.col - b.col);
      d = `M${a.x + W / 2} ${a.y + H} C${a.x + W / 2} ${bend} ${b.x + W / 2} ${bend} ${b.x + W / 2} ${b.y + H}`;
    } else {
      const down = a.row < b.row;
      d = `M${a.x + W / 2} ${a.y + (down ? H : 0)} L${b.x + W / 2} ${b.y + (down ? 0 : H)}`;
    }
    const attrs = { d, class: `link ${link.state}${link.private ? " private" : ""}`, "marker-end": "url(#arrow)" };
    if (!link.directed) attrs["marker-start"] = "url(#arrow)";
    const path = el("path", attrs, svg);
    el("title", {}, path, `${link.from} ${link.directed ? "→" : "↔"} ${link.to}: ${link.private ? "red privada" : "red pública"}`);
  }

  for (const n of graph.nodes) {
    const { x, y } = at.get(n.name);
    const group = el("g", { class: `${n.root ? "root" : ""} ${n.error ? "failed" : ""}` }, svg);
    el("rect", { x, y, width: W, height: H, rx: 8 }, group);
    el("text", { x: x + W / 2, y: y + 23, class: "name" }, group, n.name);
    el("text", { x: x + W / 2, y: y + 43 }, group, n.ip || "IP automática");
    if (n.error) el("title", {}, group, n.error);
  }
}

async function load(url) {
  const response = await fetch(url);
  if (!response.ok) throw new Error(await response.text());
  const graph = await response.json();
  draw(graph);
  return graph;
}

async function refresh() {
  button.disabled = true;
  message.textContent = "Consultando los nodos…";
  try {
    const graph = await load("api/status");
    const failed = graph.nodes.filter((n) => n.error).map((n) => n.name);
    message.textContent = failed.length ? `Sin respuesta: ${failed.join(", ")}` : `Actualizado ${new Date().toLocaleTimeString()}`;
  } catch (error) {
    message.textContent = error.message;
  } finally {
    button.disabled = false;
  }
}

button.addEventListener("click", refresh);
load("api/graph").then(refresh, (error) => { message.textContent = error.message; });

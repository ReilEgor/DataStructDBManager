
let svg, g;
let zoom;

function zoomIn() {
    svg.transition().duration(300).call(zoom.scaleBy, 1.5);
}

function zoomOut() {
    svg.transition().duration(300).call(zoom.scaleBy, 0.75);
}

function resetZoom() {
    svg.transition().duration(500).call(zoom.transform, d3.zoomIdentity);
}

function updateStatistics(stats) {
    document.querySelectorAll('.stat-value')[0].textContent = stats.total_nodes || 0;
    document.querySelector('.red-count').textContent = stats.red_nodes || 0;
    document.querySelector('.black-count').textContent = stats.black_nodes || 0;
}
async function addNode() {
    let value = document.getElementById('key-input').value.trim();
    let dataValue = document.getElementById('data-input').value.trim();
    if (!value) {
        return //TODO
    }
    try {
        const url = `http://localhost:8080/api/nodes/${encodeURIComponent(value)}`;
        const response = await fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ data: dataValue })
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }

        const data = await response.json();
        updateStatistics(data.stats);
        createTree(data.node);
        document.getElementById('key-input').value = '';
        document.getElementById('data-input').value = '';
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to add node! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to add node:', error);
    }
}

async function findNode() {
    let value = document.getElementById('key-input').value.trim();
    if (!value) {
        value = 1
    }
    try {
        const url = `http://localhost:8080/api/nodes/${encodeURIComponent(value)}`;
        const response = await fetch(url, {
            method: 'GET',
            headers: { 'Content-Type': 'application/json' },
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }

        const data = await response.json();
        updateStatistics(data.stats);
        createTree(data.node);
        document.getElementById('key-input').value = '';
        document.getElementById('data-input').value = '';
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to find node! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to find node:', error);
    }
}

async function editNode() {
    let value = document.getElementById('key-input').value.trim();
    let dataValue = document.getElementById('data-input').value.trim();
    if (!value) {
        return //TODO
    }
    try {
        const url = `http://localhost:8080/api/nodes/edit/${encodeURIComponent(value)}`;
        const response = await fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ data: dataValue })
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }

        const data = await response.json();
        updateStatistics(data.stats);
        createTree(data.node);
        document.getElementById('key-input').value = '';
        document.getElementById('data-input').value = '';
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to edit node! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to edit node:', error);
    }
}

async function findRoot(){
    try {
        const url = `http://localhost:8080/api/nodes/root`;
        const response = await fetch(url, {
            method: 'GET',
            headers: { 'Content-Type': 'application/json' },
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }

        const data = await response.json();
        updateStatistics(data.stats);
        createTree(data.node);
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to find root! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to find root:', error);
    }
}


async function removeNode() {
    let value = document.getElementById('key-input').value.trim();
    if (!value) {
        return
    }
    try {
        const url = `http://localhost:8080/api/nodes/${encodeURIComponent(value)}`;
        const response = await fetch(url, {
            method: 'DELETE',
            headers: { 'Content-Type': 'application/json' },
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }
        document.getElementById('key-input').value = '';
        document.getElementById('data-input').value = '';
        const data = await response.json();
        updateStatistics(data.stats);
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to remove node! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to remove node:', error);
    }
}

async function fillRandom() {
    try {
        const url = `http://localhost:8080/api/nodes/fillRandom`;
        const response = await fetch(url, {
            method: 'GET',
            headers: { 'Content-Type': 'application/json' },
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }

        const data = await response.json();
        updateStatistics(data.stats);
        createTree(data.node);
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to fill Random! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to fill Random:', error);
    }
}

async function clearTree() {
    try {
        const url = `http://localhost:8080/api/nodes/clear`;
        const response = await fetch(url, {
            method: 'DELETE',
            headers: { 'Content-Type': 'application/json' },
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status} ${response.statusText}`);
        }
        document.getElementById('data-input').value = '';
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        const data = await response.json();
        updateStatistics(data.stats);
    }catch (error){
        const treeElement = document.getElementById('tree');
        treeElement.innerHTML = '';
        treeElement.innerHTML = `<div style="color: #ffffff; padding: 10px; border: 1px solid #ffffff; margin: 10px;">
            <strong>Failed to clear tree! Error:</strong> ${error.message}
        </div>`;
        console.error('Failed to clear tree:', error);
    }
}

document.addEventListener('DOMContentLoaded', function() {

});

function createTree(data) {
    const convertedData = convertToD3Format(data);
    const margin = { top: 80, right: 120, bottom: 80, left: 120 };
    const container = d3.select("#tree");
    container.html("");

    svg = container.append("svg")
        .attr("width", "100%")
        .attr("height", "600px")
        .attr("preserveAspectRatio", "xMidYMid meet");

    g = svg.append("g");

    const root = d3.hierarchy(convertedData);

    const treeLayout = d3.tree()
        .nodeSize([-120, 180])
        .separation((a, b) => a.parent === b.parent ? 1 : 1.8);

    treeLayout(root);

    const nodes = root.descendants();
    const x0 = d3.min(nodes, d => d.x);
    const x1 = d3.max(nodes, d => d.x);
    const y1 = d3.max(nodes, d => d.y);

    const treeHeight = x1 - x0;
    const treeWidth = y1;

    const padding = 100;
    const fullWidth = treeWidth + margin.left + margin.right + padding * 2;
    const fullHeight = treeHeight + margin.top + margin.bottom + padding * 2;

    svg.attr("viewBox", [
        -margin.left - padding,
        x0 - margin.top - padding,
        fullWidth,
        fullHeight
    ].join(" "));

    g.selectAll(".link")
        .data(root.links())
        .enter()
        .append("path")
        .attr("class", "link")
        .attr("fill", "none")
        .attr("stroke", "#aaa")
        .attr("stroke-width", 2.5)
        .attr("d", d3.linkVertical()
            .x(d => d.x)
            .y(d => d.y)
        );

    const node = g.selectAll(".node")
        .data(nodes)
        .enter()
        .append("g")
        .attr("class", d => `node ${d.data.color || 'default'}`)
        .attr("transform", d => `translate(${d.x},${d.y})`);

    node.append("circle")
        .attr("r", 28)
        .attr("fill", d => d.data.color === 'red' ? '#e74c3c' : '#9b59b6')
        .attr("stroke", "#fff")
        .attr("stroke-width", 3);

    node.append("text")
        .attr("dy", ".35em")
        .attr("text-anchor", "middle")
        .attr("fill", "white")
        .style("font-weight", "bold")
        .text(d => d.data.name);

    node.append("text")
        .attr("dy", "2.4em")
        .attr("text-anchor", "middle")
        .attr("fill", "#222")
        .style("font-size", "11px")
        .text(d => `ID: ${d.data.id}`);

    zoom = d3.zoom()
        .scaleExtent([0.01, 50])
        .on("zoom", ({transform}) => g.attr("transform", transform));

    svg.call(zoom);

    const containerWidth = container.node().getBoundingClientRect().width;
    const containerHeight = container.node().getBoundingClientRect().height;

    const scale = Math.min(
        containerWidth / fullWidth,
        containerHeight / fullHeight,
        1
    ) * 0.9;

    const centerX = (containerWidth - fullWidth * scale) / 2;
    const centerY = (containerHeight - fullHeight * scale) / 2;

    svg.call(zoom.transform, d3.zoomIdentity
        .translate(centerX, centerY)
        .scale(scale)
    );

    svg.on("dblclick.zoom", (e) => {
        e.preventDefault();
        resetZoom();
    });
}

function setupZoom() {
    const zoom = d3.zoom()
        .scaleExtent([0.0001, 1000000])
        .on("zoom", (event) => {
            g.attr("transform", event.transform);
        });


    svg.call(zoom)
        .on("dblclick.zoom", () => {
            svg.transition().duration(300).call(zoom.transform, d3.zoomIdentity);
        });

    svg.style("cursor", "default");

    svg.on("contextmenu", (event) => {
        event.preventDefault();
    });
}

function convertToD3Format(node) {
    if (!node) return null;

    const d3Node = {
        name: node.data,
        id: node.id,
        color: node.color ? 'red' : 'black'
    };

    const children = [];

    if (node.right) children.push(convertToD3Format(node.right));
    if (node.left) children.push(convertToD3Format(node.left));
    if (children.length > 0) {
        d3Node.children = children;
    }

    return d3Node;
}
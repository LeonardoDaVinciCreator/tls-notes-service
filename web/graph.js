(function() {
  var graphState = { nodes: [], edges: [], view: { x: 0, y: 0, scale: 1 }, dragNode: null, pan: null, hoverId: null, moved: false, alpha: 0, raf: 0 };

  function worldToScreen(x, y, w, h) {
    return { x: w / 2 + x * graphState.view.scale + graphState.view.x, y: h / 2 + y * graphState.view.scale + graphState.view.y };
  }
  function screenToWorld(x, y, w, h) {
    return { x: (x - w / 2 - graphState.view.x) / graphState.view.scale, y: (y - h / 2 - graphState.view.y) / graphState.view.scale };
  }
  function getNodeRadius(node) {
    var base = 8 + Math.min(node.linksCount || 0, 12) * 1.4;
    return Math.max(5, Math.min(28, base * graphState.view.scale));
  }

  Vault.drawGraph = function() {
    var canvas = document.getElementById('graph-canvas');
    var rect = canvas.parentElement.getBoundingClientRect();
    canvas.width = rect.width; canvas.height = rect.height;

    var prevMap = {};
    graphState.nodes.forEach(function(n) { prevMap[n.id] = n; });
    var count = Math.max(1, Vault.notes.length);

    graphState.nodes = Vault.notes.map(function(n, idx) {
      var old = prevMap[n.id];
      var angle = idx * Math.PI * (3 - Math.sqrt(5));
      var rad = Math.min(canvas.width, canvas.height) * 0.28 * Math.sqrt((idx + 1) / count);
      return {
        id: n.id, note: n, title: n.title, linksCount: 0,
        x: old ? old.x : Math.cos(angle) * rad, y: old ? old.y : Math.sin(angle) * rad, vx: 0, vy: 0
      };
    });

    graphState.edges = [];
    graphState.nodes.forEach(function(src) {
      Vault.extractWikiLinks(src.note.content).forEach(function(tTitle) {
        var dst = graphState.nodes.find(function(g) { return g.title.toLowerCase() === tTitle.toLowerCase(); });
        if (dst && dst.id !== src.id) {
          var exists = graphState.edges.some(function(e) {
            return (e.source === src.id && e.target === dst.id) || (e.source === dst.id && e.target === src.id);
          });
          if (!exists) { graphState.edges.push({ source: src.id, target: dst.id }); src.linksCount++; dst.linksCount++; }
        }
      });
    });

    graphState.alpha = 1;
    startGraphLoop();
  };

  function stepGraphPhysics() {
    var nodes = graphState.nodes;
    if (!nodes.length) return;
    var springLen = 150;
    for (var i = 0; i < nodes.length; i++) { nodes[i].fx = 0; nodes[i].fy = 0; }

    for (var i = 0; i < nodes.length; i++) {
      for (var j = i + 1; j < nodes.length; j++) {
        var a = nodes[i], b = nodes[j];
        var dx = b.x - a.x, dy = b.y - a.y, distSq = dx * dx + dy * dy;
        if (distSq < 1) { dx = (Math.random() - 0.5) * 2; dy = (Math.random() - 0.5) * 2; distSq = 4; }
        var dist = Math.sqrt(distSq);
        if (dist < 260) {
          var force = 1800 / distSq, fx = (dx / dist) * force, fy = (dy / dist) * force;
          a.fx -= fx; a.fy -= fy; b.fx += fx; b.fy += fy;
        }
      }
    }

    graphState.edges.forEach(function(e) {
      var a = nodes.find(function(n) { return n.id === e.source; });
      var b = nodes.find(function(n) { return n.id === e.target; });
      if (!a || !b) return;
      var dx = b.x - a.x, dy = b.y - a.y, dist = Math.sqrt(dx * dx + dy * dy) || 1;
      var force = (dist - springLen) * 0.004, fx = (dx / dist) * force, fy = (dy / dist) * force;
      a.fx += fx; a.fy += fy; b.fx -= fx; b.fy -= fy;
    });

    for (var k = 0; k < nodes.length; k++) {
      var n = nodes[k];
      if (graphState.dragNode && graphState.dragNode.id === n.id) { n.vx = 0; n.vy = 0; continue; }
      n.vx = (n.vx + n.fx) * 0.88; n.vy = (n.vy + n.fy) * 0.88; n.x += n.vx; n.y += n.vy;
    }
    graphState.alpha *= 0.992;
  }

  function renderGraphCanvas() {
    var canvas = document.getElementById('graph-canvas');
    if (!canvas) return;
    var ctx = canvas.getContext('2d'), w = canvas.width, h = canvas.height;
    ctx.clearRect(0, 0, w, h);

    if (!graphState.nodes.length) {
      ctx.fillStyle = '#93a1ba'; ctx.font = '14px sans-serif'; ctx.textAlign = 'center';
      ctx.fillText('Создайте заметки со ссылками [[Название]], чтобы увидеть граф', w / 2, h / 2);
      return;
    }

    var hover = graphState.hoverId;
    graphState.edges.forEach(function(e) {
      var a = graphState.nodes.find(function(n) { return n.id === e.source; });
      var b = graphState.nodes.find(function(n) { return n.id === e.target; });
      if (!a || !b) return;
      var p1 = worldToScreen(a.x, a.y, w, h), p2 = worldToScreen(b.x, b.y, w, h);
      var active = hover && (e.source === hover || e.target === hover);
      ctx.strokeStyle = active ? '#7c9cff' : '#26334d';
      ctx.globalAlpha = hover ? (active ? 0.95 : 0.2) : 0.65;
      ctx.lineWidth = active ? 2.2 : 1.3;
      ctx.beginPath(); ctx.moveTo(p1.x, p1.y); ctx.lineTo(p2.x, p2.y); ctx.stroke();
    });
    ctx.globalAlpha = 1;

    graphState.nodes.forEach(function(n) {
      var p = worldToScreen(n.x, n.y, w, h), r = getNodeRadius(n), isHover = n.id === hover;
      var grad = ctx.createRadialGradient(p.x - r * 0.3, p.y - r * 0.3, 1, p.x, p.y, r);
      grad.addColorStop(0, isHover ? '#a78bfa' : '#7c9cff');
      grad.addColorStop(1, isHover ? '#7c9cff' : '#a78bfa');
      ctx.beginPath(); ctx.arc(p.x, p.y, r, 0, Math.PI * 2); ctx.fillStyle = grad; ctx.fill();
      ctx.strokeStyle = isHover ? '#ffffff' : 'rgba(255,255,255,0.2)'; ctx.lineWidth = isHover ? 2 : 1; ctx.stroke();

      var fontSize = Math.max(10, Math.min(15, 12 * graphState.view.scale));
      ctx.font = '600 ' + fontSize + 'px Inter, sans-serif';
      ctx.fillStyle = isHover ? '#ffffff' : '#e8edf7'; ctx.textAlign = 'center';
      ctx.fillText(n.title, p.x, p.y + r + 15);
    });
  }

  function startGraphLoop() {
    if (graphState.raf) return;
    function tick() {
      graphState.raf = 0;
      if (document.getElementById('sec-graph').classList.contains('hidden')) return;
      stepGraphPhysics(); renderGraphCanvas();
      if (graphState.alpha > 0.02 || graphState.dragNode) graphState.raf = requestAnimationFrame(tick);
    }
    graphState.raf = requestAnimationFrame(tick);
  }

  function hitTestNode(mx, my, w, h) {
    for (var i = graphState.nodes.length - 1; i >= 0; i--) {
      var n = graphState.nodes[i], p = worldToScreen(n.x, n.y, w, h);
      if (Math.hypot(mx - p.x, my - p.y) <= getNodeRadius(n) + 5) return n;
    }
    return null;
  }

  var gCanvas = document.getElementById('graph-canvas');
  gCanvas.addEventListener('pointerdown', function(e) {
    var rect = gCanvas.getBoundingClientRect(), mx = e.clientX - rect.left, my = e.clientY - rect.top;
    var hit = hitTestNode(mx, my, gCanvas.width, gCanvas.height);
    gCanvas.setPointerCapture(e.pointerId); graphState.moved = false;
    if (hit) {
      var world = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
      graphState.dragNode = { id: hit.id, ox: hit.x - world.x, oy: hit.y - world.y };
      graphState.alpha = Math.max(graphState.alpha, 0.5);
    } else {
      graphState.pan = { sx: mx, sy: my, vx: graphState.view.x, vy: graphState.view.y };
    }
    gCanvas.classList.add('is-grabbing'); startGraphLoop();
  });

  gCanvas.addEventListener('pointermove', function(e) {
    var rect = gCanvas.getBoundingClientRect(), mx = e.clientX - rect.left, my = e.clientY - rect.top;
    if (graphState.dragNode) {
      var world = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
      var node = graphState.nodes.find(function(n) { return n.id === graphState.dragNode.id; });
      if (node) { node.x = world.x + graphState.dragNode.ox; node.y = world.y + graphState.dragNode.oy; }
      graphState.moved = true; graphState.alpha = Math.max(graphState.alpha, 0.35); startGraphLoop(); return;
    }
    if (graphState.pan) {
      var dx = mx - graphState.pan.sx, dy = my - graphState.pan.sy;
      if (Math.abs(dx) + Math.abs(dy) > 3) graphState.moved = true;
      graphState.view.x = graphState.pan.vx + dx; graphState.view.y = graphState.pan.vy + dy;
      renderGraphCanvas(); return;
    }
    var hit = hitTestNode(mx, my, gCanvas.width, gCanvas.height);
    var nextHover = hit ? hit.id : null;
    if (nextHover !== graphState.hoverId) { graphState.hoverId = nextHover; renderGraphCanvas(); }
    gCanvas.style.cursor = hit ? 'pointer' : 'grab';
  });

  gCanvas.addEventListener('pointerup', function(e) {
    var dragged = graphState.dragNode, wasMoved = graphState.moved;
    graphState.dragNode = null; graphState.pan = null; gCanvas.classList.remove('is-grabbing');
    if (gCanvas.hasPointerCapture(e.pointerId)) gCanvas.releasePointerCapture(e.pointerId);
    if (dragged && !wasMoved) {
      var node = graphState.nodes.find(function(n) { return n.id === dragged.id; });
      if (node) { document.querySelector('[data-sec="notes"]').click(); Vault.selectNote(node.note); }
    }
  });

  gCanvas.addEventListener('wheel', function(e) {
    e.preventDefault();
    var rect = gCanvas.getBoundingClientRect(), mx = e.clientX - rect.left, my = e.clientY - rect.top;
    var before = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
    graphState.view.scale = Math.min(3.2, Math.max(0.3, graphState.view.scale * Math.exp(-e.deltaY * 0.0015)));
    var after = screenToWorld(mx, my, gCanvas.width, gCanvas.height);
    graphState.view.x += (after.x - before.x) * graphState.view.scale;
    graphState.view.y += (after.y - before.y) * graphState.view.scale;
    renderGraphCanvas();
  }, { passive: false });

  function zoomGraphBy(factor) {
    var cx = gCanvas.width / 2, cy = gCanvas.height / 2;
    var before = screenToWorld(cx, cy, gCanvas.width, gCanvas.height);
    graphState.view.scale = Math.min(3.2, Math.max(0.3, graphState.view.scale * factor));
    var after = screenToWorld(cx, cy, gCanvas.width, gCanvas.height);
    graphState.view.x += (after.x - before.x) * graphState.view.scale;
    graphState.view.y += (after.y - before.y) * graphState.view.scale;
    renderGraphCanvas();
  }

  document.getElementById('graph-zoom-in').addEventListener('click', function() { zoomGraphBy(1.25); });
  document.getElementById('graph-zoom-out').addEventListener('click', function() { zoomGraphBy(0.8); });
  document.getElementById('graph-reset').addEventListener('click', function() { graphState.view = { x: 0, y: 0, scale: 1 }; graphState.alpha = 0.5; startGraphLoop(); });
  document.getElementById('btn-redraw-graph').addEventListener('click', Vault.drawGraph);
})();

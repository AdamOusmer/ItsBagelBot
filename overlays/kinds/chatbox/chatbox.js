// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

(function (page) {
  const root = document.getElementById('chatbox');
  let view = null;
  let previous = '';

  page.register('chatbox', {
    start: function (body) {
      const widget = body.document.widget;
      if (widget?.kind !== 'chatbox') return this.stop();
      const signature = JSON.stringify(widget.settings);
      if (view && previous === signature) return;
      this.stop();
      view = new window.BagelChatbox(root, widget.settings);
      previous = signature;
    },
    feed: function (name, data) {
      if (!view) return;
      if (name === 'chat_reset') view.receive(null);
      if (name === 'chat') view.receive(data);
    },
    test: function () {
      if (!view) return;
      const at = new Date().toISOString();
      view.append([{ id: 'test-' + at, kind: 'chat', seq: 0, at, user: { name: 'BagelBot' }, message: { text: 'Chatbox test' } }]);
    },
    stop: function () {
      view?.dispose();
      view = null;
    }
  });
})(overlayPage);

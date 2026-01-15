<template>
  <div class="mb-3 message-container d-flex" :class="{ 'justify-content-end': isMine }">
    <div class="message-bubble position-relative"
      :class="[ isMine ? 'ms-auto align-self-end own-bubble' : 'other-bubble' ]">

      <!-- Forwarded -->
      <div v-if="localMessage.type === 'forward'" class="text-muted fst-italic mb-2">
        <i class="bi bi-arrow-right me-2"></i>
        Forwarded
      </div>

      <!-- Reply to -->
      <div v-if="localMessage.type === 'reply' && replyMessage" class="mb-2">
        <div class="text-muted">
          <i class="bi bi-reply me-2"></i>
          Reply to: <span class="fw-bold">{{ replyMessage.sender.name }}</span>
        </div>
        <div v-if="replyMessage.text">{{ replyMessage.text }}</div>
        <div v-else>Photo <i class="bi bi-image"></i></div>
        <div class="border-top border-muted my-2"></div>
      </div>

      <!-- Sender Information -->
      <div v-if="(localMessage.sender && localMessage.sender.userId ? localMessage.sender.userId.replace(/^u_/, '') !== userId : true)"
        class="fw-bold">{{ localMessage.sender.name }}</div>
      
      <!-- Message Content (photo + optional caption) -->
      <div>
        <img v-if="localMessage.mediaUrl" :src="makeFullUrl(localMessage.mediaUrl)" class="img-fluid mb-2" alt="Message Media" />
        <img v-else-if="localMessage.photo" :src="`data:image/png;base64,${localMessage.photo}`" class="img-fluid mb-2" alt="Message Photo" />
        <p class="mb-0" v-if="localMessage.text">{{ localMessage.text }}</p>
      </div>

      <!-- Message Status (delivered or read) -->
      <div class="d-flex align-items-center message-meta">
        <small class="text-muted me-2">{{ formatTimestamp(localMessage.timestamp) }}</small>
        <span v-if="isMine" class="d-inline-flex align-items-center gap-1" :title="statusLabel">
          <i v-if="localMessage.status === 'read'" class="bi bi-check-all text-primary"></i>
          <i v-else-if="localMessage.status === 'delivered' || localMessage.status === 'received'" class="bi bi-check-all text-muted"></i>
          <i v-else class="bi bi-check text-muted"></i>
          <small class="text-muted status-label">{{ statusLabel }}</small>
        </span>
      </div>

      <!-- Reactions: show number and user that reacted -->
      <div v-if="reactions.length" class="mt-2 d-flex align-items-center">
        <span
          v-for="group in reactions"
          :key="group.emoji"
          class="me-2 badge bg-light border"
          :class="{ 'bg-primary text-white': group.reactedByMe }"
          :title="reactionTitle(group)"
          aria-label="Reaction authors"
          style="cursor: pointer; padding: .35rem .6rem;"
        >
          <span class="me-1">{{ group.emoji }}</span>
          <small>{{ group.count }}</small>
          <small v-if="group.users && group.users.length" class="d-block text-muted" style="font-size: 0.7rem; line-height: 1;">
            {{ reactionTitle(group) }}
          </small>
        </span>
      </div>

      <!-- Visible action buttons -->
      <div class="mt-3 d-flex flex-wrap gap-2 action-buttons" :class="{ 'justify-content-end': isMine }">
        <button class="btn btn-outline-secondary btn-sm" @click.stop="reply">
          <i class="bi bi-reply me-1"></i> Reply
        </button>
        <button class="btn btn-outline-secondary btn-sm" @click.stop="forward">
          <i class="bi bi-arrow-right me-1"></i> Forward
        </button>
        <button
          class="btn btn-outline-secondary btn-sm"
          @click.stop="hasCommented ? uncomment() : toggleReactionsMenu()"
        >
          <i :class="hasCommented ? 'bi bi-x me-1' : 'bi bi-emoji-smile me-1'"></i>
          {{ hasCommented ? 'Remove reaction' : 'React' }}
        </button>
        <button v-if="isMine"
          class="btn btn-outline-danger btn-sm" @click.stop="deleteMessage">
          <i class="bi bi-trash me-1"></i> Delete
        </button>
      </div>

      <!-- Reactions List -->
      <div
        v-if="showReactionsMenu"
        class="bg-white border rounded p-2 shadow mt-2"
      >
        <span
          v-for="emoji in emojis"
          :key="emoji"
          class="d-inline-flex align-items-center justify-content-center me-2 btn btn-outline-secondary p-2"
          style="width: 2.5rem; height: 2.5rem; font-size: 1.5rem; transition: transform 0.2s ease;"
          @click.stop="addReaction(emoji)"
        >
          {{ emoji }}
        </span>
      </div>

    </div>
  </div>
</template>
  
<script>
  import { deleteMessage, replyMessage, commentMessage, uncommentMessage } from "@/services/axios";
  import { makeFullUrl } from "@/services/axios";
  export default { // foundamental component to display a message inside a conversation
    props: {
      message: {
        type: Object,
        required: true,
      },
      conversationId: {
        type: Number,
        required: true,
      },
      messages: {
        type: Array,
        required: true,
      },
    },
    data() {
      return {
        localMessage: {},
        showReactionsMenu: false,
        userId: null,
        replyMessage: null,
        emojis: ["😄", "😍", "😢", "👍", "👎"], // list of possible emoji to comment
        reactions: [], // reactions to display
        hasCommented: false, // the current user has commented or not
      };
    },
    computed: {
      isMine() { // check if the message was sent by the current user
        const senderId = this.localMessage.sender && this.localMessage.sender.userId
          ? String(this.localMessage.sender.userId).replace(/^u_/, '')
          : null;
        const me = this.userId ? String(this.userId).replace(/^u_/, '') : null;
        return !!senderId && !!me && senderId === me;
      },
      statusLabel() { // get the status label based on message status
        const status = (this.localMessage && this.localMessage.status) ? String(this.localMessage.status).toLowerCase() : '';
        if (status === 'read') return 'Read';
        if (status === 'delivered') return 'Delivered';
        return 'Sent';
      }
    },
    methods: {
      makeFullUrl,
      formatTimestamp(timestamp) {
        const date = new Date(timestamp);
        return date.toLocaleString();
      },
      handleOutsideClick(event) {
        // check if the click occurred outside the component
        if (!this.$el.contains(event.target)) {
          this.showReactionsMenu = false;
        }
      },
      toggleReactionsMenu() {
        this.showReactionsMenu = !this.showReactionsMenu;
      },
      async addReaction(emoji) {
        try {
          console.log("Adding reaction:", emoji);
          const response = await commentMessage(this.userId, this.conversationId, this.localMessage.id, emoji);
          // response should be the created reaction object
          const created = response && (response.id || response.reactionId) ? response : null;
          if (created) {
            // normalize to comment shape expected by frontend mapping
            const newComment = {
              commentId: created.id || created.reactionId || null,
              content: created.emoji || created.content || emoji,
              sender: { userId: created.userId || created.user?.userId || (this.userId ? 'u_' + this.userId : null), name: created.userName || created.user?.name || localStorage.getItem('username') }
            };
            this.localMessage.comments = this.localMessage.comments || [];
            this.localMessage.comments.push(newComment); // add to local comments array for immediate UI update
            // keep a normalized reactions array for displaying authors
            const newReaction = {
              reactionId: created.id || created.reactionId || null,
              emoji: created.emoji || emoji,
              userId: created.userId || created.user?.userId || (this.userId ? 'u_' + this.userId : null),
              userName: created.userName || created.user?.name || localStorage.getItem('username')
            };
            this.localMessage.reactions = this.localMessage.reactions || [];
            this.localMessage.reactions.push(newReaction);
          }
          this.$emit('add-comment');
          this.gatherReactions();
          this.showReactionsMenu = false;
        } catch (error) {
          console.error("Error adding reaction:", error);
        }
      },
      reply() { // emit reply event to parent
        this.$emit('message-reply', this.localMessage);
      },
      forward() { // emit forward event to parent
        this.$emit('message-forward', this.localMessage);
      },
      async deleteMessage() {
        try { // confirm deletion
          const ok = window.confirm("Delete this message?");
          if (!ok) return;
          console.log("Deleting message:", this.localMessage);
          const response = await deleteMessage(this.userId, this.conversationId, this.localMessage.id);
          this.$emit('message-deleted');
        } catch (error) {
          console.error("Error deleting message:", error);
        }
      },
      findReplyMessage() {
        if (this.localMessage.type === 'reply' && this.localMessage.replyToMessageId) {
          // search the reply message to display the original content
          this.replyMessage = this.messages.find(msg => msg.id == this.localMessage.replyToMessageId);
        }
      },
      gatherReactions() {
        // build grouped reactions: emoji, count and users
        const rawReactions = (this.localMessage.reactions && Array.isArray(this.localMessage.reactions))
          ? this.localMessage.reactions
          : (this.localMessage.comments && Array.isArray(this.localMessage.comments) ? this.localMessage.comments : []);
        if (rawReactions.length) {
          const groups = {};
          rawReactions.forEach(r => {
            const emoji = r.emoji || r.content || '';
            if (!emoji) return;
            const uid = r.userId ? String(r.userId).replace(/^u_/, '') : (r.sender && r.sender.userId ? String(r.sender.userId).replace(/^u_/, '') : '');
            const name = r.userName || (r.sender && r.sender.name) || 'Unknown';
            if (!groups[emoji]) groups[emoji] = { emoji, count: 0, users: [], reactedByMe: false };
            groups[emoji].count += 1; // increment count
            groups[emoji].users.push({ userId: uid, name, id: r.reactionId || r.commentId || r.id || null }); // add user to list
            if (String(uid) === String(this.userId)) groups[emoji].reactedByMe = true;
          });
          this.reactions = Object.keys(groups).map(k => groups[k]); // convert to array
          this.hasCommented = rawReactions.some(r => {
            const sid = r.userId ? String(r.userId).replace(/^u_/, '') : (r.sender && r.sender.userId ? String(r.sender.userId).replace(/^u_/, '') : ''); // check if current user has commented
            return sid === String(this.userId);
          });
        } else {
          this.reactions = [];
          this.hasCommented = false;
        }
      },
      reactionTitle(group) {
        if (!group || !group.users || !group.users.length) return 'No reactors yet';
        const names = group.users.map(u => u && (u.name || u.userId || 'Unknown')).filter(Boolean);
        return names.join(', ');
      },
      async uncomment() {
        try {
          const comment = this.localMessage.comments && Array.isArray(this.localMessage.comments) ? this.localMessage.comments.find((comment) => {
            const sid = comment && comment.sender && comment.sender.userId ? String(comment.sender.userId).replace(/^u_/, '') : '';
            return sid === String(this.userId);
          }) : null;
          if (comment) {
            console.log("Comment removing", comment.content);
            await uncommentMessage(this.userId, this.conversationId, this.localMessage.id, comment.commentId || comment.id);
            // remove locally so UI updates immediately
            this.localMessage.comments = this.localMessage.comments.filter(c => (c.commentId || c.id) !== (comment.commentId || comment.id));
          }
          // also clean reactions cache to keep authors list in sync
          if (this.localMessage.reactions && Array.isArray(this.localMessage.reactions)) {
            this.localMessage.reactions = this.localMessage.reactions.filter(r => {
              const uid = r.userId ? String(r.userId).replace(/^u_/, '') : '';
              return uid !== String(this.userId);
            });
          }
          this.$emit('remove-comment');
          this.gatherReactions();
        } catch (error) {
          console.error("Error removing comment:", error);
        }
      },
    },
    mounted() {
      const userId = localStorage.getItem("userId");
      this.userId = userId;
      // initialize local copy to avoid mutating the prop directly
      this.localMessage = JSON.parse(JSON.stringify(this.message || {}));
      this.findReplyMessage();
      this.gatherReactions();
      // add a listener to detect clicks outside the component
      document.addEventListener("click", this.handleOutsideClick);
    },
    beforeUnmount() {
      // remove the listener to avoid memory leaks
      document.removeEventListener("click", this.handleOutsideClick);
    },
    watch: {
      messages: {
        handler(newMessages) {
          this.gatherReactions();
          this.findReplyMessage();
        },
        deep: true,
        immediate: true,
      },
      message: {
        handler(newVal) {
          // keep local copy in sync when parent changes
          this.localMessage = JSON.parse(JSON.stringify(newVal || {}));
          this.findReplyMessage();
          this.gatherReactions();
        },
        deep: true,
        immediate: true,
      }
    },
  };
  </script>

<style scoped>
.message-container {
  width: 100%;
}

.message-bubble {
  padding: 10px 12px 8px;
  border-radius: 18px;
  background-color: #ffffff;
  max-width: 75%;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.12);
  border: 1px solid #e5e7eb;
  position: relative;
  transition: transform 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease;
}

.message-bubble:hover {
  background-color: #f5f7fb;
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.12);
  transform: translateY(-1px);
}

.own-bubble {
  background-color: #d9fdd3;
}

.own-bubble:hover {
  background-color: #c6f3be;
}

.other-bubble {
  background-color: #ffffff;
}

.message-bubble::after {
  content: '';
  position: absolute;
  width: 12px;
  height: 12px;
  top: 16px;
  background: inherit;
  transform: rotate(45deg);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
}

.other-bubble::after {
  left: -6px;
  border-radius: 0 0 0 6px;
  border-left: 1px solid #e5e7eb;
  border-bottom: 1px solid #e5e7eb;
}

.own-bubble::after {
  right: -6px;
  border-radius: 0 0 6px 0;
  border-top: 1px solid #b5dba3;
  border-right: 1px solid #b5dba3;
}

img {
  max-width: 220px;
  max-height: 220px;
  object-fit: contain;
}

.message-bubble p {
  font-size: 0.95rem;
  line-height: 1.4;
  margin-bottom: 4px;
}

.message-bubble small {
  color: #6b7280;
}

.action-buttons .btn {
  padding: 4px 8px;
  font-size: 0.85rem;
}

.btn-outline-secondary:hover {
  background-color: #f0f0f0;
  border-color: #ccc;
  color: #000;
}
</style>
  
<template>
  <div
    class="modal fade"
    tabindex="-1"
    role="dialog"
    ref="modal"
    aria-labelledby="forwardModalLabel"
    aria-hidden="true"
  >
    <div class="modal-dialog modal-dialog-scrollable" role="document">
      <div class="modal-content">
        <div class="modal-header">
          <h5 class="modal-title" id="forwardModalLabel">Forward Message</h5>
          <button type="button" class="btn-close" aria-label="Close" @click="close"></button>
        </div>
        <div class="modal-body">
          <div class="text-muted mb-2">
            Your conversations: <!-- list of conversations to forward to -->
          </div>
          <div class="list-group" style="max-height: 270px;">
            <li
              v-for="conversation in conversations"
              :key="conversation.conversationId"
              class="list-group-item mb-2 rounded"
              :class="{'list-group-item-active': selectedConversation && selectedConversation.conversationId === conversation.conversationId}" 
              @click="selectConversation(conversation)"
              style="cursor: pointer;"
            > <!-- selected conversation highlight -->
              <div class="d-flex align-items-center">
                <img
                  v-if="(conversation.photoUrl && !conversation._photoBroken) || conversation.photo"
                  :src="conversation.photoUrl ? makeFullUrl(conversation.photoUrl) : `data:image/png;base64,${conversation.photo}`"
                  alt="Conversation photo"
                  class="rounded-circle me-2"
                  style="width: 36px; height: 36px; object-fit: cover;"
                  @error.stop="onConversationPhotoError(conversation)"
                />
                <i v-else class="bi bi-person-circle me-2" style="font-size: 32px;"></i>
                <span>{{ conversation.name }}</span>
              </div>
            </li>
          </div>
          <hr>
          <div class="text-muted mb-2"> <!-- is possible to forward to a user not in conversations -->
            Or select another user to start a new conversation:
          </div>
          <input
            type="text"
            v-model="searchQuery"
            class="form-control mb-3"
            placeholder="Search users"
            @input="onUserSearchInput"
          />
          <div class="list-group" style="max-height: 270px;">
            <li
              v-for="user in availableUsers"
              :key="user.userId"
              class="list-group-item mb-2 rounded"
              :class="{'list-group-item-active': selectedUser && selectedUser.name === user.name}"
              @click="selectUser(user)"
              style="cursor: pointer;"
            >
              <div class="d-flex align-items-center">
                <img
                  v-if="(user.photoUrl && !user._photoBroken) || user.photo"
                  :src="user.photoUrl ? makeFullUrl(user.photoUrl) : `data:image/png;base64,${user.photo}`"
                  alt="User photo"
                  class="rounded-circle me-2"
                  style="width: 36px; height: 36px; object-fit: cover;"
                  @error.stop="onUserPhotoError(user)"
                />
                <i v-else class="bi bi-person-circle me-2" style="font-size: 32px;"></i>
                <span>{{ user.name }}</span>
              </div>
            </li>
          </div>
        </div>
        <div class="modal-footer">
          <button
            type="button"
            class="btn btn-success"
            :disabled="!selectedConversation && !selectedUser"
            @click="forwardMessage"
          >
            Forward
          </button>
          <button type="button" class="btn btn-danger" @click="close">
            Close
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { getMyConversations, forwardMessage, searchUsers, addConversation, getConversation, makeFullUrl } from "@/services/axios";

export default {
  props: {
    message: Object,
    conversationId: [String, Number],
    originConversation: {
      type: Object,
      default: null,
    },
  },
  data() {
    return {
      conversations: [],
      availableUsers: [],
      selectedConversation: null,
      selectedUser: null,
      searchQuery: '',
      searchDebounce: null,
      originPeerId: null,
      originPeerName: null,
    };
  },
  methods: {
    makeFullUrl,
    onConversationPhotoError(conv) {
      // hide broken image and show fallback icon
      if (conv) conv._photoBroken = true;
    },
    onUserPhotoError(user) {
      if (user) user._photoBroken = true;
    },
    open() {
      const modal = new bootstrap.Modal(this.$refs.modal);
      modal.show();
      this.fetchConversations();
      this.selectedConversation = null;
      this.selectedUser = null;
      this.searchQuery = '';
      this.availableUsers = [];
      this.originPeerId = null;
      this.originPeerName = null;
      this.resolveOriginPeer();
    },
    close() {
      const modal = bootstrap.Modal.getInstance(this.$refs.modal);
      modal.hide();
      this.selectedConversation = null;
      this.selectedUser = null;
    },
    async fetchConversations() {
      try {
        const userId = localStorage.getItem("userId");
        const response = await getMyConversations(userId);
        // do not considera the origin conversation in the list
        this.conversations = (response || []).filter(c => c.conversationId !== this.conversationId);
      } catch (error) {
        console.error("Error fetching conversations", error);
      }
    },
    async fetchAvailableUsers(userId, query) {
      try {
        if (!query || query.trim().length === 0) { // avoid fetching on empty query
          this.availableUsers = [];
          return;
        }
        const allUsers = await searchUsers(userId, query.trim()); // API call to search users
        const loggedInUserName = localStorage.getItem("username");
        const userInConversations = this.conversations.map(c => c.name);
        const originPeerName = (this.originConversation && (this.originConversation.kind === 'direct' || this.originConversation.type === 'direct'))
          ? this.originConversation.name
          : null;
        this.availableUsers = allUsers.filter(user => {
          const alreadyInConversations = userInConversations.includes(user.name);
          const isSelf = user.name === loggedInUserName;
          const isOriginDirectPeer = (originPeerName && user.name === originPeerName) || (this.originPeerId && user.userId === this.originPeerId);
          return !alreadyInConversations && !isSelf && !isOriginDirectPeer; // return users not already in conversations, not self, and not the origin direct peer
        });
      } catch (error) {
        console.error("Error fetching users", error);
      }
    },
    onUserSearchInput() {
      if (this.searchDebounce) clearTimeout(this.searchDebounce);
      this.searchDebounce = setTimeout(() => this.searchUsersList(), 400);
    },
    async searchUsersList() {
      const userId = localStorage.getItem("userId");
      await this.fetchAvailableUsers(userId, this.searchQuery);
    },
    async resolveOriginPeer() { // useful to fetch available users excluding the origin peer
      // only relevant for direct conversations, to avoid forwarding to self
      if (!this.originConversation || !this.conversationId) return;
      const isDirect = this.originConversation.kind === 'direct' || this.originConversation.type === 'direct';
      if (!isDirect) return;
      try {
        const userId = localStorage.getItem("userId");
        const resp = await getConversation(userId, this.conversationId, { limit: 5 });
        const msgs = resp?.messages || resp || [];
        const myId = String(userId).replace(/^u_/, '');
        for (let i = msgs.length - 1; i >= 0; i--) {
          const m = msgs[i];
          const sid = m.senderId || (m.sender && m.sender.userId) || null;
          if (!sid) continue;
          const cleanSid = String(sid).replace(/^u_/, '');
          if (cleanSid !== myId) {
            this.originPeerId = sid;
            this.originPeerName = m.senderName || (m.sender && m.sender.name) || this.originConversation.name;
            return;
          }
        }
        this.originPeerName = this.originConversation.name;
      } catch (err) {
        console.warn('Could not resolve origin peer', err);
        this.originPeerName = this.originConversation.name;
      }
    },
    selectConversation(conversation) {
      this.selectedConversation = conversation;
      this.selectedUser = null;
    },
    selectUser(user) {
      this.selectedUser = user;
      this.selectedConversation = null;
    },
    async forwardMessage() {
      try {
        const userId = localStorage.getItem("userId");
        // Forward to existing conversation
        if (this.selectedConversation) {
          await forwardMessage(userId, this.conversationId, this.message.id, this.selectedConversation.conversationId);
        } else if (this.selectedUser) {
          // prevent forwarding to the same user of the origin conversation 
          const originPeerName = (this.originConversation && (this.originConversation.kind === 'direct' || this.originConversation.type === 'direct'))
            ? this.originConversation.name
            : null;
          const resp = await addConversation(userId, this.selectedUser.userId, "direct");
          const convId = resp?.conversationId || resp?.id || (resp?.conversations && resp.conversations[0]?.id) || null;
          // if backend returns existing conversation and it's the origin, block
          if (convId && String(convId) === String(this.conversationId)) {
            alert('Forwarding to the same conversation is not allowed.');
            return;
          }
          this.selectedConversation = { conversationId: convId, name: this.selectedUser.name };
          await forwardMessage(userId, this.conversationId, this.message.id, convId);
        }
        this.$emit("forward-sent");
        this.close();
      } catch (error) {
        console.error("Error forwarding message:", error);
      }
    },
  },
};
</script>

<style scoped>
  .modal-content {
    border-radius: 0.5rem;
  }

  .list-group-item-active {
    background-color: #cce5ff;
    color: #004085;
  }

  .list-group-item-active:hover {
    background-color: #b8daff;
  }
</style>
<template>
    <div
      class="modal fade"
      tabindex="-1"
      role="dialog"
      ref="modal"
      aria-labelledby="addMemberModalLabel"
      aria-hidden="true"
    >
      <div class="modal-dialog" role="document">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title" id="addMemberModalLabel">Add Members</h5>
            <button type="button" class="btn-close" @click="close"></button>
          </div>
          <div class="modal-body">
            <div class="mb-3">
              <label class="form-label">Select Users</label>
              <div class="mb-2">
                <input type="text" class="form-control" v-model="query" placeholder="Search users by name" @input="search" />
              </div>
              <div class="user-list">
                <div
                  v-for="user in searchResults"
                  :key="user.userId"
                  class="user-item d-flex justify-content-between align-items-center"
                  @click="toggleUserSelection(user)"
                >
                  <div class="d-flex align-items-center">
                    <div class="user-photo me-3">
                      <img v-if="user.photoUrl || user.photo" :src="user.photoUrl ? makeFullUrl(user.photoUrl) : `data:image/png;base64,${user.photo}`" alt="User Photo" />
                      <i v-else class="bi bi-person-circle" style="font-size: 30px;"></i>
                    </div>
                    <span>{{ user.name }}</span>
                    <span v-if="user.userId === userId" class="badge">YOU</span>
                    <span v-if="isMember(user)" class="badge bg-secondary ms-2">MEMBER</span>
                  </div>
                  <input
                    type="checkbox"
                    :value="user.userId"
                    :checked="isSelected(user) || isMember(user)"
                    :disabled="isMember(user)"
                    @click.stop="toggleUserSelection(user)"
                  />
                </div>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button type="button" class="btn btn-secondary" @click="close">Close</button>
            <button
              type="button"
              class="btn btn-primary"
              @click="addMembers"
              :disabled="selectedUsers.length === 0"
            >
              Add Members
            </button>
          </div>
        </div>
      </div>
    </div>
  </template>
  
  <script>
  import { searchUsers, getGroup, addToGroup, makeFullUrl } from "@/services/axios";
  
  export default {
    data() {
      return {
        conversationId: null,
        selectedUsers: [],
        searchResults: [],
        userId: null,
        query: '',
        groupMemberIds: new Set(),
      };
    },
    methods: {
      makeFullUrl,
      // Helper method updated for Array
      isMember(user) {
        const id = user.userId || user.id || user.UserId || '';
        const norm = String(id).replace(/^u_/, '');
        return this.groupMemberIds.has(norm);
      },
      async open(conversationId) {
        this.conversationId = conversationId;
        const modal = new bootstrap.Modal(this.$refs.modal);
        modal.show();
        this.reset();
  
        const userId = localStorage.getItem("userId");
        this.userId = userId;

        // Load members first, then search. 
        // We decouple them so search doesn't fail if group fetch fails.
        await this.loadGroupMembers();

        // initialize with empty to trigger vowel heuristic in search()
        this.query = '';
        this.search();
      },
      close() {
        const modal = bootstrap.Modal.getInstance(this.$refs.modal);
        modal.hide();
        this.reset();
      },
      reset() {
        this.selectedUsers = [];
        this.searchResults = [];
        this.groupMemberIds = new Set();
      },
      async loadGroupMembers() {
        try {
          const group = await getGroup(this.userId, this.conversationId);
          const normId = (id) => String(id || '').replace(/^u_/, '');
          
          if (group && Array.isArray(group.members)) {
             group.members.forEach(m => {
               const mid = m.id || m.userId || null;
               if (mid) this.groupMemberIds.add(normId(mid));
             });
          }
        } catch (error) {
           console.error("Warning: could not load group members to filter list", error);
           // Continue without filtering members (better than showing nothing)
        }
      },
      async search() {
        try {
          const q = (this.query || '').trim();
          let allUsers = [];

          if (!q || q === '*') {
            // Cannot use wildcard on backend allowed chars.
            // Heuristic: search for vowels to populate the list with "many" users
            const vowels = ['a', 'e', 'i', 'o', 'u'];
            const promises = vowels.map(v => searchUsers(this.userId, v));
            const results = await Promise.all(promises);
            allUsers = results.flat();
          } else {
             allUsers = await searchUsers(this.userId, q);
          }

          // Helper to normalize IDs
          const normId = (id) => String(id || '').replace(/^u_/, '');
          const myId = normId(this.userId);

          // Deduplicate allUsers just in case
          const uniqueUsersMap = new Map();
          // Use normalized ID as key for deduplication
          allUsers.forEach(u => uniqueUsersMap.set(normId(u.userId), u));
          
          // Use the pre-fetched groupMemberIds to filter
          this.searchResults = Array.from(uniqueUsersMap.values()).filter(user => {
            const uid = normId(user.userId || user.id || user.UserId || '');
            // Exclude self AND existing members
            return uid !== myId && !this.groupMemberIds.has(uid);
          });
        } catch (error) {
          console.error("Error searching users:", error);
        }
      },
      isSelected(user) {
        return this.selectedUsers.some(
          (selectedUser) => selectedUser.userId === user.userId
        );
      },
      toggleUserSelection(user) {
        if (this.isMember(user)) {
             return; // Cannot toggle existing members
        }
        if (user.userId === this.userId) {
          alert("You cannot add yourself. You are already in the group.");
          return;
        }
        const index = this.selectedUsers.findIndex(
          (selectedUser) => selectedUser.userId === user.userId
        );
        if (index === -1) {
          this.selectedUsers.push(user);
        } else {
          this.selectedUsers.splice(index, 1);
        }
      },
      async addMembers() {
        try {
          const userId = localStorage.getItem("userId");
          for (const user of this.selectedUsers) {
            await addToGroup(userId, this.conversationId, user.name);
          }
          this.close();
        } catch (error) {
          console.error("Error adding members:", error);
        }
      },
    },
  };
  </script>
  
<style scoped>
  .user-photo img {
    width: 40px;
    height: 40px;
    object-fit: cover;
    border-radius: 50%;
  }
</style>


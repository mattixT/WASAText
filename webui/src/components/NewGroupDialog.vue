<template>
    <div
      class="modal fade"
      tabindex="-1"
      role="dialog"
      ref="modal"
      aria-labelledby="newGroupModalLabel"
      aria-hidden="true"
    >
      <div class="modal-dialog" role="document">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title" id="newGroupModalLabel">Create New Group</h5>
            <button type="button" class="btn-close" @click="close"></button>
          </div>
          <div class="modal-body">
            <div class="mb-3">
              <label for="groupName" class="form-label">Group Name</label>
              <input
                type="text"
                id="groupName"
                class="form-control"
                v-model="groupName"
                placeholder="Enter group name"
              />
            </div>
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
                  <span v-if="user.userId == userId" class="badge">YOU</span>
                </div>
                <input
                  type="checkbox"
                  :value="user.userId"
                  :checked="isSelected(user) || user.userId == userId"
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
              @click="createGroup"
              :disabled="!groupName || selectedUsers.length === 0"
            >
              Create Group
            </button>
          </div>
        </div>
      </div>
    </div>
  </template>
  
<script>
  import { searchUsers, makeFullUrl } from "@/services/axios";
  export default {
    data() {
      return {
        groupName: "",
        selectedUsers: [],
        searchResults: [],
        query: '',
        userId: null,
      };
    },
    methods: {
      makeFullUrl,
      open() {
        const modal = new bootstrap.Modal(this.$refs.modal);
        modal.show();
        this.reset();

        // Get userId from localStorage
        const userId = localStorage.getItem("userId");
        this.userId = userId;
        // populate initial list with empty query to trigger vowel heuristic
        this.query = '';
        this.search();
      },
      close() {
        const modal = bootstrap.Modal.getInstance(this.$refs.modal);
        modal.hide();
        this.reset();
      },
      reset() {
        this.groupName = "";
        this.selectedUsers = [];
        this.searchResults = [];
      },
      createGroup() {
        if (this.groupName && this.selectedUsers.length > 0) {
          this.$emit("create-group", {
            name: this.groupName,
            users: this.selectedUsers,
          });
          this.close();
        }
      },
      async search() {
        try {
          const q = (this.query || '').trim();
          let rawUsers = [];

          if (!q || q === '*') {
            // Cannot use wildcard on backend allowed chars.
            // Heuristic: search for vowels to populate the list with "many" users
            const vowels = ['a', 'e', 'i', 'o', 'u'];
            const promises = vowels.map(v => searchUsers(this.userId, v));
            const results = await Promise.all(promises);
            rawUsers = results.flat();
          } else {
             console.log("Searching users for:", q);
             rawUsers = await searchUsers(this.userId, q);
          }
          
          // Helper to normalize IDs (strip 'u_' prefix if present)
          const normId = (id) => String(id || '').replace(/^u_/, '');
          const myId = normId(this.userId);

          // Deduplicate based on userId and filter out self
          const uniqueMap = new Map();
          rawUsers.forEach(u => {
             const rawId = String(u.userId);
             const uid = normId(rawId);
             
             if (uid !== myId) {
                if (!uniqueMap.has(uid)) {
                   uniqueMap.set(uid, u);
                }
             }
          });
          
          this.searchResults = Array.from(uniqueMap.values());
        } catch (error) {
          console.error("Error searching users:", error);
        }
      },
      isSelected(user) {
        return this.selectedUsers.some(selectedUser => selectedUser.userId === user.userId);
      },
      toggleUserSelection(user) {
        if (user.userId == this.userId) {
            alert("You cannot deselect yourself. You are already in the group.");
          return;
        }
        const index = this.selectedUsers.findIndex(selectedUser => selectedUser.userId === user.userId);
        if (index === -1) {
          // Add user if not selected
          this.selectedUsers.push(user);
        } else {
          // Remove user if already selected
          this.selectedUsers.splice(index, 1);
        }
      },
    },
  };
  </script>
  
<style scoped>
  .modal-content {
    border-radius: 0.5rem;
  }
  .user-list {
    max-height: 200px;
    overflow-y: auto;
  }
  .user-item {
    padding: 10px;
    border-bottom: 1px solid #ddd;
  }
  .user-item:last-child {
    border-bottom: none;
  }
  .user-photo img {
    width: 40px;
    height: 40px;
    object-fit: cover;
    border-radius: 50%;
  }
  .badge {
    background-color: #17a2b8;
    color: white;
    font-size: 12px;
    padding: 3px 7px;
    border-radius: 3px;
    margin-left: 10px;
  }
</style>

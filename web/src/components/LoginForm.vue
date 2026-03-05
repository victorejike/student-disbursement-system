<template>
  <div class="login-form">
    <h2>Student Login</h2>
    <form @submit.prevent="login">
      <div>
        <label>Email:</label>
        <input v-model="email" type="email" required />
      </div>
      <div>
        <label>Password:</label>
        <input v-model="password" type="password" required />
      </div>
      <button type="submit">Login</button>
    </form>
    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>

<script>
import axios from "axios";

export default {
  data() {
    return {
      email: "",
      password: "",
      error: "",
    };
  },
  methods: {
    async login() {
      this.error = "";
      try {
        const res = await axios.post("http://localhost:8080/api/login", {
          email: this.email,
          password: this.password,
        });

        const token = res.data.token;
        localStorage.setItem("jwt_token", token);

        // Redirect to student dashboard
        this.$router.push("/student");
      } catch (err) {
        this.error = err.response?.data || "Login failed!";
      }
    },
  },
};
</script>

<style scoped>
.error {
  color: red;
}
</style>
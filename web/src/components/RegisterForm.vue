<template>
  <div class="register-form">
    <h2>Student Registration</h2>
    <form @submit.prevent="register">
      <div>
        <label>Email:</label>
        <input v-model="email" type="email" required />
      </div>
      <div>
        <label>Password:</label>
        <input v-model="password" type="password" required />
      </div>
      <div>
        <label>Full Name:</label>
        <input v-model="fullName" type="text" required />
      </div>
      <div>
        <label>Registration Number:</label>
        <input v-model="registrationNumber" type="text" required />
      </div>
      <button type="submit">Register</button>
    </form>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="success" class="success">{{ success }}</p>
  </div>
</template>

<script>
import axios from "axios";

export default {
  data() {
    return {
      email: "",
      password: "",
      fullName: "",
      registrationNumber: "",
      error: "",
      success: "",
    };
  },
  methods: {
    async register() {
      this.error = "";
      this.success = "";
      try {
        // Call backend register endpoint
        const res = await axios.post("http://localhost:8080/api/register", {
          email: this.email,
          password: this.password,
          role: "student",
        });

        const user = res.data;

        // Optionally, create a student record
        await axios.post("http://localhost:8080/api/student/create", {
          user_id: user.id,
          full_name: this.fullName,
          registration_number: this.registrationNumber,
        });

        this.success = "Registration successful!";
        this.email = "";
        this.password = "";
        this.fullName = "";
        this.registrationNumber = "";
      } catch (err) {
        this.error = err.response?.data || "Registration failed!";
      }
    },
  },
};
</script>

<style scoped>
.error {
  color: red;
}
.success {
  color: green;
}
</style>